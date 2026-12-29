package services

import (
	"bytes"
	"encoding/json"
	"learnify/server/internal/pkg/constant"

	"learnify/server/internal/aitask"
	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/repositories"
	"learnify/shared/agentapi"
	questioncontent "learnify/shared/question/content"

	"gorm.io/gorm"
)

func ExamGradingPolicy() aitask.SkillPolicy {
	return aitask.SkillPolicy{
		Authorize:    authorizeGrading,
		ReserveModel: reserveGradeCall,
		Payload: func(tx *gorm.DB, t *model.AITask, in agentapi.SkillInput) (json.RawMessage, error) {
			input, err := loadGradeInput(tx, t, in)
			if err != nil {
				return nil, err
			}
			return json.Marshal(input)
		},
		Validate: func(tx *gorm.DB, t *model.AITask, data json.RawMessage) error {
			var in agentapi.SkillInput
			if json.Unmarshal([]byte(t.Input), &in) != nil {
				return aitask.ErrConflict
			}
			input, err := loadGradeInput(tx, t, in)
			if err != nil {
				return err
			}
			var out gradeResult
			decoder := json.NewDecoder(bytes.NewReader(data))
			decoder.DisallowUnknownFields()
			if decoder.Decode(&out) != nil {
				return aitask.ErrConflict
			}
			return out.validate(input)
		},
	}
}

func authorizeGrading(tx *gorm.DB, t *model.AITask) error {
	if t.TaskKey() != agentapi.SkillRun {
		return aitask.ErrForbidden
	}
	e := repositories.Use(tx).Exam
	exam, err := e.Where(e.ID.Eq(t.BusinessID), e.AIGrading.Is(true), e.PublishedBy.Eq(t.CreatedBy)).
		First()
	if err != nil {
		return err
	}
	permission := constant.PermissionExamManage
	if exam.CourseID != nil {
		permission = constant.PermissionCourseManage
	}
	if err := CheckPermission(tx, t.CreatedBy, permission); err != nil {
		return err
	}
	// Retire obsolete work during claim, before sending any input to a Worker.
	if t.Status == model.AIQueued {
		return checkGradeDemand(tx, t)
	}
	return nil
}

func buildGradeInput(
	q dto.ExamQuestionContent,
	ref gradeRequest,
	item *model.ExamPaperItem,
) gradeInput {
	in := gradeInput{
		Kind:        q.Kind,
		Stem:        q.Stem,
		Known:       q.AnswerKey,
		Notes:       q.GradingNotes,
		Explanation: q.Explanation,
		BlankIDs:    q.BlankIDs,
	}
	if q.Standard != nil {
		in.Rubric = q.Standard.Text
	}
	in.Options = make(map[uint64]questioncontent.Document, len(q.Options))
	for _, o := range q.Options {
		in.Options[o.ID] = o.Content
	}
	if ref.Item == 0 {
		in.Candidate = ref.Candidate
		return in
	}
	in.Response = item.Answer
	in.Points = item.Points
	if ref.Candidate != nil {
		in.Known = ref.Candidate.merge(in.Known)
		if q.Standard == nil {
			in.Rubric = ref.Candidate.Rubric
		}
	}
	return in
}

func loadGradeInput(tx *gorm.DB, t *model.AITask, in agentapi.SkillInput) (gradeInput, error) {
	var ref gradeRequest
	var input gradeInput
	if json.Unmarshal(in.Payload, &ref) != nil {
		return input, aitask.ErrConflict
	}
	switch gradeSkill(in.Skill) {
	case solveSkill:
		if ref.Item != 0 || ref.Candidate != nil {
			return input, aitask.ErrConflict
		}
	case verifySkill:
		if ref.Item != 0 || ref.Candidate == nil {
			return input, aitask.ErrConflict
		}
	case scoreSkill:
		if ref.Item == 0 {
			return input, aitask.ErrConflict
		}
	default:
		return input, aitask.ErrConflict
	}
	q := repositories.Use(tx)
	f := q.ExamSourceQuestion
	source, err := f.Where(f.ExamID.Eq(t.BusinessID), f.ID.Eq(ref.Source)).First()
	if err != nil {
		return input, err
	}
	var question dto.ExamQuestionContent
	if json.Unmarshal([]byte(source.QuestionContent), &question) != nil ||
		gradingDigest(question.Standard) != ref.Version {
		return input, aitask.ErrConflict
	}
	var item *model.ExamPaperItem
	if ref.Item != 0 {
		i := q.ExamPaperItem
		item, err = i.Where(i.ID.Eq(ref.Item), i.SourceQuestionID.Eq(ref.Source)).First()
		if err != nil {
			return input, err
		}
		if !answered(item.Answer) {
			return input, aitask.ErrConflict
		}
	}
	return buildGradeInput(question, ref, item), nil
}

// Shared tasks may continue for another identical response after a takeover.
// Fence every model call with the current standard and remaining demand.
func checkGradeDemand(tx *gorm.DB, t *model.AITask) error {
	var in agentapi.SkillInput
	var ref gradeRequest
	if json.Unmarshal([]byte(t.Input), &in) != nil || json.Unmarshal(in.Payload, &ref) != nil {
		return aitask.ErrConflict
	}
	input, err := loadGradeInput(tx, t, in)
	if err != nil {
		return err
	}
	q := repositories.Use(tx)
	i, a := q.ExamPaperItem, q.ExamAttempt
	pending := i.Select(i.ID).
		Join(a, a.ExamPaperID.EqCol(i.ExamPaperID), a.OrganizationID.EqCol(i.OrganizationID)).
		Where(a.ExamID.Eq(t.BusinessID), a.GradingState.Eq(gradeRunning),
			i.SourceQuestionID.Eq(ref.Source), i.GradeSource.Eq(""), i.ReviewReason.Eq(""))
	if ref.Item != 0 {
		pending = pending.Where(i.Points.Eq(input.Points), i.Answer.Eq(input.Response))
	}
	if _, err := pending.Take(); err != nil {
		if missing(err) {
			return aitask.ErrConflict
		}
		return err
	}
	return nil
}

func reserveGradeCall(tx *gorm.DB, t *model.AITask) error {
	if err := checkGradeDemand(tx, t); err != nil {
		return err
	}
	e := repositories.Use(tx).Exam
	update, err := e.Where(
		e.ID.Eq(t.BusinessID),
		e.AIGrading.Is(true),
		e.GradingCalls.Lt(
			config.Current().Agent.Limits().MaxExamCalls,
		),
	).UpdateSimple(e.GradingCalls.Add(1))
	if err != nil {
		return err
	}
	if update.RowsAffected != 1 {
		return aitask.ErrLimit
	}
	return nil
}
