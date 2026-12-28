package dto

type Department struct {
	NamedItem
	ParentID uint64 `json:"parentId"`
	Members  int64  `json:"members"`
}

type DepartmentOverview struct {
	Departments  []Department `json:"departments"`
	TotalMembers int64        `json:"totalMembers"`
}
