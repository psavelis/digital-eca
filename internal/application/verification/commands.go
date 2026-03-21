package verification

// InitSessionCommand is the input DTO for creating a Face Liveness session.
type InitSessionCommand struct{}

// InitSessionResponse is returned to the frontend after a liveness session
// is created. The SessionID is forwarded to the browser AWS Amplify SDK.
type InitSessionResponse struct {
	SessionID string `json:"session_id"`
}

// VerifyAgeCommand is the input DTO for the age-verification pipeline.
// DocumentImage bytes are processed entirely in memory and must never be
// stored or logged (LGPD Art. 46).
type VerifyAgeCommand struct {
	RequestID         string
	UserID            string
	CPF               string
	LivenessSessionID string
	DocumentImage     []byte
}
