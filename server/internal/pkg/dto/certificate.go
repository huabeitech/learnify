package dto

import (
	"time"

	"learnify/server/internal/pkg/certificate"
)

type SaveCertificateRequest struct {
	ID      uint64             `json:"id"`
	Name    string             `json:"name"`
	Design  certificate.Design `json:"design"`
	Enabled bool               `json:"enabled"`
	Public  bool               `json:"public"`
}

type CertificateResponse struct {
	ID        uint64             `json:"id"`
	Name      string             `json:"name"`
	Design    certificate.Design `json:"design"`
	Enabled   bool               `json:"enabled"`
	Public    bool               `json:"public"`
	RuleCount int64              `json:"ruleCount"`
	Count     int64              `json:"count"`
}

type CertificateOption struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Department   string  `json:"department,omitempty"`
	RuleID       uint64  `json:"ruleId,omitempty"`
	Condition    string  `json:"condition,omitempty"`
	DepartmentID *uint64 `json:"departmentId,omitempty"`
}

type CertificateOptionsResponse struct {
	Organization string              `json:"organization"`
	Sources      []CertificateOption `json:"sources"`
	People       []CertificateOption `json:"people"`
}

type CertificateProof struct {
	certificate.Design
	Course       string    `json:"course"`
	Exam         string    `json:"exam"`
	Score        *int      `json:"score"`
	Pass         *int      `json:"pass"`
	Organization string    `json:"organization"`
	Confirmed    time.Time `json:"confirmed"`
}

type CertificateCandidate struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Date string `json:"date"`
	Skip string `json:"skip"`
}

type AwardCertificateRequest struct {
	RuleID  *uint64  `json:"ruleId"`
	Users   []string `json:"users"`
	Date    string   `json:"date"`
	Note    string   `json:"note"`
	Confirm bool     `json:"confirm"`
}

type CertificateIssueResponse struct {
	ID         uint64           `json:"id"`
	Number     string           `json:"number"`
	Token      string           `json:"token"`
	Holder     string           `json:"holder"`
	Name       string           `json:"name"`
	Department string           `json:"department"`
	Source     string           `json:"source"`
	Date       string           `json:"date"`
	Achieved   string           `json:"achieved"`
	Until      string           `json:"until"`
	Status     string           `json:"status"`
	Reason     string           `json:"reason"`
	Proof      CertificateProof `json:"proof"`
	Note       string           `json:"note"`
	Actor      string           `json:"actor"`
	RevokedBy  string           `json:"revokedBy"`
	RevokedAt  *time.Time       `json:"revokedAt"`
}

type CertificateIssueQuery struct {
	Rule, Certificate, Keyword, Status, Source, Department string
	From, To, Expiry                                       string
}

type CertificateVerificationResponse struct {
	Name   string `json:"name"`
	Number string `json:"number"`
	Holder string `json:"holder"`
	Issuer string `json:"issuer"`
	Date   string `json:"date"`
	Until  string `json:"until"`
	Status string `json:"status"`
}

type SaveCertificateRuleRequest struct {
	CertificateID uint64   `json:"certificateId"`
	Enabled       bool     `json:"enabled"`
	Sources       []string `json:"sources"`
}

type CertificateRuleQuery struct{ Keyword, Kind, Status, Certificate, Source string }

type CertificateRuleResponse struct {
	ID                 uint64    `json:"id"`
	CertificateID      uint64    `json:"certificateId"`
	CertificateName    string    `json:"certificateName"`
	CertificateEnabled bool      `json:"certificateEnabled"`
	Source             string    `json:"source"`
	Title              string    `json:"title"`
	Condition          string    `json:"condition"`
	Enabled            bool      `json:"enabled"`
	EffectiveAt        time.Time `json:"effectiveAt"`
}
