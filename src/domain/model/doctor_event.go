package model

import "time"

// DoctorEventTipo classifies doctor-originated WebSocket events
type DoctorEventTipo string

const (
	TipoDoctorEstadoActualizado DoctorEventTipo = "estado_actualizado" // doctor changed clinical status
	TipoDoctorNotaClinica       DoctorEventTipo = "nota_clinica"       // doctor added a clinical note
)

// PatientNote represents a structured clinical entry written by a staff member
type PatientNote struct {
	ID         string    `json:"id"`
	Content    string    `json:"content"`
	AuthorID   string    `json:"author_id"`
	AuthorName string    `json:"author_name"`
	CreatedAt  time.Time `json:"created_at"`
}

// DoctorEvent is published after every doctor mutation.
// Targeted to nurses and admins connected to the WebSocket hub.
type DoctorEvent struct {
	Tipo                DoctorEventTipo `json:"tipo"`
	PacienteID          string          `json:"paciente_id"`
	NombrePaciente      string          `json:"nombre_paciente"`
	DoctorID            string          `json:"doctor_id"`
	NombreDoctor        string          `json:"nombre_doctor"`
	NuevoEstado         PatientStatus   `json:"nuevo_estado,omitempty"`
	UltimaActualizacion string          `json:"ultima_actualizacion,omitempty"`
	// Only present when Tipo == TipoDoctorNotaClinica
	Nota *PatientNote `json:"nota,omitempty"`
}
