package model

import "time"

// PacienteEstadoEventTipo classifies nurse-originated WebSocket events
type PacienteEstadoEventTipo string

const (
	TipoEstadoActualizado PacienteEstadoEventTipo = "estado_actualizado" // status changed, no note
	TipoNotaRapida        PacienteEstadoEventTipo = "nota_rapida"        // status changed + quick note
	TipoNotaClinicaEnf    PacienteEstadoEventTipo = "nota_clinica"       // structured clinical note by nurse
)

// PacienteEstadoEvent is published after every nurse mutation.
// Targeted to doctors and admins connected to the WebSocket hub.
type PacienteEstadoEvent struct {
	Tipo               PacienteEstadoEventTipo `json:"tipo"`
	PacienteID         string                  `json:"paciente_id"`
	NombrePaciente     string                  `json:"nombre_paciente"`
	EnfermeroID        string                  `json:"enfermero_id"`
	NombreEnfermero    string                  `json:"nombre_enfermero"`
	NuevoEstado        PatientStatus           `json:"nuevo_estado,omitempty"`
	NotaRapida         string                  `json:"nota_rapida,omitempty"`
	UltimaActualizacion string                 `json:"ultima_actualizacion,omitempty"`
	// Only present when Tipo == TipoNotaClinicaEnf
	NoteID      string    `json:"note_id,omitempty"`
	NoteContent string    `json:"note_content,omitempty"`
	NoteDate    time.Time `json:"note_date,omitempty"`
}
