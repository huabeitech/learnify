package dto

type NamedItem struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type TreeMove struct {
	TargetID  uint64 `json:"targetId"`
	Placement string `json:"placement"`
}

// UploadFile carries multipart data between the handler and service.
type UploadFile struct {
	Name string
	Data []byte
}
