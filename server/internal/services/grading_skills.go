package services

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"time"

	"learnify/server/internal/aitask"
	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/shared/agentapi"
	qkind "learnify/shared/question/enums"
)

const ExamGradingBusiness = "exam.grading"

type gradeSkill string

const (
	solveSkill  gradeSkill = "exam-solve"
	verifySkill gradeSkill = "exam-verify"
	scoreSkill  gradeSkill = "exam-grade"
)

type gradeQueue struct {
	service *Scope
	exam    *model.Exam
	workers aitask.Workers
}

type gradeQuestion struct {
	queue   *gradeQueue
	item    *model.ExamPaperItem
	content dto.ExamQuestionContent
}

// The queue contains only scoped references and derived standards. Responses
// are loaded from the submitted paper only for an individual scoring request.
type gradeRequest struct {
	Source    uint64       `json:"source"`
	Version   string       `json:"version"`
	Item      uint64       `json:"item,omitempty"`
	Candidate *gradeResult `json:"candidate,omitempty"`
}

func gradingDigest(value any) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(examJSON(value))))
}

func needsSolution(q dto.ExamQuestionContent) bool {
	if q.Kind != qkind.QuestionKindEssay {
		return true
	}
	return q.Standard == nil && (q.AnswerKey.Reference == "" || q.GradingNotes == "")
}

func (g *gradeQuestion) verifiedSolution() (*gradeResult, error) {
	solution, err := g.run(solveSkill, nil)
	if err != nil || solution == nil {
		return nil, err
	}
	verified, err := g.run(verifySkill, solution)
	if err != nil || verified == nil {
		return nil, err
	}
	slices.Sort(solution.OptionIDs)
	slices.Sort(verified.OptionIDs)
	if !reflect.DeepEqual(solution, verified) {
		g.item.ReviewReason = "独立解题与复核结果不一致，请人工确认"
		return nil, nil
	}
	return solution, nil
}

func (g *gradeQuestion) evaluate() error {
	q := &g.content
	var standard *gradeResult
	if needsSolution(*q) {
		solution, err := g.verifiedSolution()
		if err != nil || solution == nil {
			return err
		}
		standard = solution
		q.Rubric = solution.Rubric
		q.AnswerKey = solution.merge(q.AnswerKey)
	}
	// Open-ended blanks need semantic grading only when the verified key does not match.
	if q.Kind != qkind.QuestionKindEssay &&
		(q.Rubric == "" || objectivelyCorrect(q.Kind, q.AnswerKey, g.item.Answer)) {
		gradeByRule(g.item, *q)
		g.item.GradeSource = gradeSourceKey
		g.item.QuestionContent = examJSON(q)
		return nil
	}
	if q.Standard != nil {
		q.Rubric = q.Standard.Text
	}
	result, err := g.run(scoreSkill, standard)
	if err != nil || result == nil {
		return err
	}
	g.item.QuestionContent = examJSON(q)
	g.item.Correct = result.Correct
	g.item.AwardedPoints = result.Score
	g.item.ReviewComment = result.Comment
	g.item.GradeSource = gradeSourceAI
	return nil
}

// Only fill missing blanks. Teacher-supplied alternatives are authoritative.
func (r gradeResult) merge(key dto.AnswerKey) dto.AnswerKey {
	if len(r.OptionIDs) > 0 {
		key.OptionIDs = r.OptionIDs
		return key
	}
	if len(r.Blanks) == 0 {
		return key
	}
	blanks := make(dto.BlankSettings, len(r.Blanks))
	maps.Copy(blanks, key.Blanks)
	key.Blanks = blanks
	for id, blank := range r.Blanks {
		if key.Blanks[id].Answer == "" {
			key.Blanks[id] = blank
		}
	}
	return key
}

func (g *gradeQuestion) run(skill gradeSkill, candidate *gradeResult) (*gradeResult, error) {
	exam, item := g.queue.exam, g.item
	ref := gradeRequest{
		Source:    item.SourceQuestionID,
		Version:   gradingDigest(g.content.Standard),
		Candidate: candidate,
	}
	if skill == scoreSkill {
		ref.Item = item.ID
	}
	digest := ref.requestKey(skill, exam.ID, item)
	t := &model.AITask{
		Kind: agentapi.SkillRun.Kind, Version: agentapi.SkillRun.Version, CreatedBy: *exam.PublishedBy,
		BusinessType: ExamGradingBusiness, BusinessID: exam.ID,
		RequestKey: digest, RequestHash: digest,
	}
	db := g.queue.service.DB
	existing, err := aitask.FindRequest(db, t)
	switch {
	case missing(err):
		if err = g.enqueue(t, skill, ref); err != nil {
			var denied *httpx.CodeError
			if errors.As(err, &denied) &&
				(denied.Code == httpx.CodeForbidden || denied.Code == httpx.CodeInvalidParam) {
				item.ReviewReason = denied.Message + "，请人工评阅"
				return nil, nil
			}
			return nil, err
		}
	case err != nil:
		return nil, err
	default:
		t = existing
	}
	if item.ReviewReason != "" {
		return nil, nil
	}
	if t.Status == model.AISucceeded {
		var out gradeResult
		if err = json.Unmarshal([]byte(t.Result), &out); err != nil {
			return nil, err
		}
		if out.Review != "" {
			item.ReviewReason = out.Review
			return nil, nil
		}
		return &out, nil
	}
	needs, valid := t.CapabilityList()
	switch {
	case t.Status == model.AIFailed && t.ErrorCode == model.AIQuota:
		item.ReviewReason = entitlement.ErrBudget.Error() + "，请人工评阅"
	case !t.Status.Active() || !t.Deadline.After(time.Now()):
		item.ReviewReason = "AI 未能完成评阅，请人工核实"
	case time.Since(t.CreatedAt) > workerGrace && (!valid || !g.queue.workers.Supports(needs...)):
		item.ReviewReason = manualReviewReason
	}
	return nil, nil
}

func (g *gradeQuestion) enqueue(t *model.AITask, skill gradeSkill, ref gradeRequest) error {
	limits := config.Current().Agent.Limits()
	if g.queue.exam.GradingCalls >= limits.MaxExamCalls {
		g.item.ReviewReason = "本场考试已达到 AI 调用上限，请人工评阅"
		return nil
	}
	t.Deadline = time.Now().Add(time.Duration(limits.MaxMinutes) * time.Minute)
	in := agentapi.SkillInput{Skill: string(skill), Payload: json.RawMessage(examJSON(ref))}
	payload := buildGradeInput(g.content, ref, g.item)
	data, err := json.Marshal(payload)
	if err != nil || agentapi.ValidateSkillJSON(data) != nil || in.Validate() != nil {
		g.item.ReviewReason = "题目或作答材料过大，请人工评阅"
		return nil
	}
	ids, files, err := GradingService.gradeImages(g.queue.service, g.content)
	if errors.Is(err, aitask.ErrLimit) || missing(err) {
		g.item.ReviewReason = "题目图片缺失或过大，请人工评阅"
		return nil
	}
	if err != nil {
		return err
	}
	in.ImageIDs = ids
	return aitask.CreateSkill(g.queue.service.DB, t, agentapi.SkillRun, in, files...)
}

func (*gradingService) gradeImages(
	s *Scope,
	q dto.ExamQuestionContent,
) ([]string, []uint64, error) {
	ids := q.Stem.ImageIDs()
	for _, o := range q.Options {
		ids = append(ids, o.Content.ImageIDs()...)
	}
	ids = append(ids, q.AnswerKey.Reference.ImageIDs()...)
	ids = append(ids, q.GradingNotes.ImageIDs()...)
	ids = append(ids, q.Explanation.ImageIDs()...)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	if len(ids) > agentapi.MaxSkillImages {
		return nil, nil, aitask.ErrLimit
	}
	var files []uint64
	a, f := s.Q.QuestionAsset, s.Q.Attachment
	var size int64
	for _, id := range ids {
		asset, err := a.Where(a.ID.Eq(id)).First()
		if err != nil {
			return nil, nil, err
		}
		file, err := f.Where(f.ID.Eq(asset.AttachmentID), f.ContentType.Eq("image/png")).First()
		if err != nil {
			return nil, nil, err
		}
		size += file.Size
		if size > agentapi.MaxInput {
			return nil, nil, aitask.ErrLimit
		}
		files = append(files, file.ID)
	}
	return ids, files, nil
}

func (ref gradeRequest) requestKey(
	skill gradeSkill,
	examID string,
	item *model.ExamPaperItem,
) string {
	// Identical submissions share a result, not a learner identity.
	key := fmt.Sprintf("%s/%s/%d/%s", skill, examID, ref.Source, ref.Version)
	if ref.Candidate != nil {
		key += "/" + gradingDigest(ref.Candidate)
	}
	if skill == scoreSkill {
		key += fmt.Sprintf("/%d/%s", item.Points, gradingDigest(item.Answer))
	}
	return gradingDigest(key)
}
