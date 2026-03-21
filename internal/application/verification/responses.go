package verification

// VerifyAgeResponse is the output DTO returned after the pipeline completes.
// No PII is included.
type VerifyAgeResponse struct {
	AuditID       string  `json:"audit_id"`
	Passed        bool    `json:"passed"`
	AgeConfirmed  bool    `json:"age_confirmed"`
	FaceMatch     bool    `json:"face_match"`
	Similarity    float32 `json:"similarity"`
	LivenessScore float32 `json:"liveness_score"`
	FailureReason string  `json:"failure_reason,omitempty"`
}
