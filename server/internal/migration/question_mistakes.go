package migration

import "gorm.io/gorm"

func init() {
	register(2026122401, "从现有练习作答初始化错题本", seedQuestionMistakes)
}

// 同一题可能在多次练习中出现。窗口分别确定最近一次作答和最近一次答错的来源，
// 仅迁移仍能关联到原题的客观判分记录。已有错题保留线上写入的状态。
func seedQuestionMistakes(db *gorm.DB) error {
	return db.Exec(`
WITH graded AS (
    SELECT a.organization_id, g.user_id, i.question_id,
           a.answer, a.is_correct, a.submitted_at,
           COUNT(*) FILTER (WHERE NOT a.is_correct) OVER subject AS wrong_count,
           MIN(a.submitted_at) FILTER (WHERE NOT a.is_correct) OVER subject AS first_wrong,
           MAX(a.submitted_at) FILTER (WHERE NOT a.is_correct) OVER subject AS last_wrong,
           FIRST_VALUE(i.practice_id) OVER (subject ORDER BY a.is_correct, a.submitted_at DESC, a.id DESC) AS wrong_source,
           ROW_NUMBER() OVER (subject ORDER BY a.submitted_at DESC, a.id DESC) AS latest
    FROM practice_answer a
    JOIN practice_progress g ON g.id = a.progress_id AND g.organization_id = a.organization_id
    JOIN practice_item i ON i.id = a.practice_item_id AND i.practice_id = g.practice_id
        AND i.organization_id = a.organization_id
    WHERE a.is_correct IS NOT NULL
    WINDOW subject AS (PARTITION BY a.organization_id, g.user_id, i.question_id)
)
INSERT INTO question_mistake (
    organization_id, user_id, question_id, practice_id, wrong_count, last_wrong_at,
    last_answer, last_correct, last_answered_at, created_at, updated_at
)
SELECT organization_id, user_id, question_id, wrong_source, wrong_count, last_wrong,
       answer, is_correct, submitted_at, first_wrong, submitted_at
FROM graded WHERE latest = 1 AND wrong_count > 0
ON CONFLICT (organization_id, user_id, question_id) DO NOTHING`).Error
}
