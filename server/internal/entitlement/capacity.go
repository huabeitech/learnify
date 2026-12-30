package entitlement

import (
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"

	"gorm.io/gorm"
)

// CheckMemberSlot 和 CheckStorage 必须在写入事务中调用。
// 先锁定组织权益行，再统计用量，避免多个请求同时占用最后的额度。
func CheckMemberSlot(tx *gorm.DB, id uint64) error {
	p, _, err := Load(tx, id, true)
	if err != nil || p.Members < 0 {
		return err
	}
	used, err := EnabledMembers(tx, id)
	if err != nil {
		return err
	}
	if used >= p.Members {
		return httpx.NewError(httpx.CodeConflict, "学员名额已满，请先停用不再使用的账号或升级套餐")
	}
	return nil
}

func StorageBytes(db *gorm.DB, id uint64) (int64, error) {
	a := repositories.Use(db).Attachment
	var size struct{ Bytes int64 }
	err := a.Where(a.OrganizationID.Eq(id)).Select(a.Size.Sum().As("bytes")).Scan(&size)
	return size.Bytes, err
}

func CheckStorage(tx *gorm.DB, id uint64, size int64) error {
	p, _, err := Load(tx, id, true)
	if err != nil || p.Storage < 0 {
		return err
	}
	used, err := StorageBytes(tx, id)
	if err != nil {
		return err
	}
	if size > (p.Storage<<20)-used {
		return httpx.NewError(httpx.CodeConflict, "组织存储空间不足")
	}
	return nil
}
