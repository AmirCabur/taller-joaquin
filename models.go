package main

type ObjetoEncontrado struct {
	ID                 int    `json:"id"`
	UsuarioReportaID   int    `json:"usuario_reporta_id"`
	Titulo             string `json:"titulo"`
	DescripcionPublica string `json:"descripcion_publica"`
	DetalleOculto      string `json:"detalle_oculto,omitempty"`
	LugarHallazgo      string `json:"lugar_hallazgo"`
	BloqueClase        string `json:"bloque_clase"`
	FechaHallazgo      string `json:"fecha_hallazgo"`
	FotoURL            string `json:"foto_url"`
	Estado             string `json:"estado"`
}

type Reclamo struct {
	ID                int    `json:"id"`
	ObjetoID          *int   `json:"objeto_id"`
	UsuarioReclamaID  int    `json:"usuario_reclama_id"`
	DescripcionPrueba string `json:"descripcion_prueba"`
	LugarPerdida      string `json:"lugar_perdida"`
	FechaPerdida      string `json:"fecha_perdida"`
	FotoPruebaURL     string `json:"foto_prueba_url"`
	Estado            string `json:"estado"`
}

type MensajeChat struct {
	ID        int    `json:"id"`
	ReclamoID int    `json:"reclamo_id"`
	EmisorID  int    `json:"emisor_id"`
	Contenido string `json:"contenido"`
	EnviadoEn string `json:"enviado_en"`
}
