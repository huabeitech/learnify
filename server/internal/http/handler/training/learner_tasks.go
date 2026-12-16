package training

import (
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/httpx/params"
)

func readLearnerTaskGroup(query params.QueryParams) (group dto.LearnerTaskGroup, err error) {
	err = query.ReadFilters(
		params.Filter("group", &group, func(raw string) (dto.LearnerTaskGroup, error) {
			switch value := dto.LearnerTaskGroup(raw); value {
			case dto.LearnerTaskActive, dto.LearnerTaskOther:
				return value, nil
			default:
				return "", httpx.NewError(httpx.CodeInvalidParam, "任务分组无效")
			}
		}),
	)
	return
}
