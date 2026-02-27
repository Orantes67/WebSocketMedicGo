package model

// PatientStatus is the clinical state of a patient as defined by the external API.
// These values are received in events and forwarded to WebSocket clients as-is.
type PatientStatus string

const (
	StatusStable      PatientStatus = "Estable"
	StatusObservation PatientStatus = "Observación"
	StatusCritical    PatientStatus = "Crítico"
)
