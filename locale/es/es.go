// Package es is the Spanish locale: the texts of the components, dates as
// 21/03/2026 and numbers as 1.234,56, as they are written in Spain and in
// most of South America. An application that does not import it does not
// ship it.
//
//	ui.SetLocale(&es.Locale)
//
// The currency is left empty, since each country has its own, and Mexico
// and some others write numbers as 1,234.56. Copy the locale and change
// what differs:
//
//	mx := es.Locale
//	mx.Decimal, mx.Group, mx.Currency = ".", ",", "$"
//	ui.SetLocale(&mx)
//
// The texts were written without review by a native speaker.
package es

import (
	"strconv"

	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
)

// Workspace are the texts of admin.Workspace about unsaved work:
//
//	ws := admin.NewWorkspace().Texts(es.Workspace)
var Workspace = admin.WorkspaceTexts{
	Unsaved:      "sin guardar",
	CloseUnsaved: "¿Cerrar sin guardar?",
	UnsavedIn:    func(title string) string { return title + " tiene cambios que no se han guardado." },
	UnsavedCount: func(n int) string { return strconv.Itoa(n) + " pantallas tienen cambios que no se han guardado." },
}

// Locale is Spanish.
var Locale = ui.Locale{
	Date: ui.DateLocale{
		Months:   [12]string{"Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio", "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"},
		Weekdays: [7]string{"Dom", "Lun", "Mar", "Mié", "Jue", "Vie", "Sáb"},
		DayNames: [7]string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"},
		Order:    "dmy", Sep: "/",
		Open: "Elegir fecha", Previous: "Mes anterior", Next: "Mes siguiente",
	},
	Decimal: ",", Group: ".",
	Close: "Cerrar", Dismiss: "Descartar", Confirm: "Confirmar", Cancel: "Cancelar", Clear: "Limpiar",
	Resize:     "Redimensionar",
	ColorShade: "Saturación y brillo", ColorHue: "Tono", ColorCode: "Código del color",
	Loading:       "Cargando",
	ShowPassword:  "Mostrar la contraseña",
	TypeToConfirm: func(name string) string { return "Escriba " + name + " para confirmar" },
	Retry:         "Reintentar",
	LogLevels:     [4]string{"Información", "Aviso", "Error", "Depuración"},
	LogToEnd:      "Ir al final",
	LogNewLines: func(n int) string {
		if n == 1 {
			return "1 línea nueva"
		}
		return strconv.Itoa(n) + " líneas nuevas"
	},
	Copy: "Copiar", Copied: "Copiado",
	ChooseTime: "Elegir hora", DatePart: "Fecha", TimePart: "Hora",
	NoResults:  "Sin resultados",
	Remove:     func(label string) string { return "Quitar " + label },
	Pagination: "Paginación", PreviousPage: "Página anterior", NextPage: "Página siguiente",
	PageOf: func(page, pages int) string {
		return "Página " + strconv.Itoa(page) + " de " + strconv.Itoa(pages)
	},
	FilterColumn: func(title string) string { return "Filtrar " + title },
	ColumnMenu:   func(title string) string { return "Opciones de " + title },
	FilterApply:  "Filtrar", FilterCondition: "Condición", FilterValue: "Valor", FilterUpTo: "Hasta", FilterAny: "Cualquiera",
	TextConditions:   [5]string{"Contiene", "Empieza por", "Termina en", "Es igual a", "No contiene"},
	NumberConditions: [6]string{"Es igual a", "Como mínimo", "Mayor que", "Como máximo", "Menor que", "Entre"},
	SortAscending:    "Orden ascendente", SortDescending: "Orden descendente",
	PinToStart: "Fijar al inicio", PinToEnd: "Fijar al final", Unpin: "Soltar", HideColumn: "Ocultar la columna",
	GroupHint: "Arrastre el título de una columna aquí para agrupar por ella", GroupByColumn: "Agrupar por esta columna", Ungroup: "Dejar de agrupar por esta columna",
	EditRow: "Editar la fila", SaveRow: "Guardar",
	FirstPage: "Primera página", LastPage: "Última página", ItemsPerPage: "elementos por página",
	PageNumber: func(page int) string { return "Página " + strconv.Itoa(page) },
	ItemsOf: func(from, to, total int) string {
		if total == 0 {
			return "Ningún elemento"
		}
		return strconv.Itoa(from) + " - " + strconv.Itoa(to) + " de " + strconv.Itoa(total) + " elementos"
	},
	LoadMore:    "Cargar más",
	CloseOthers: "Cerrar las demás", CloseAll: "Cerrar todas",
	StepDone: "completado", StepInvalid: "requiere atención",
	SelectAllRows: "Seleccionar todas las filas", SelectRow: "Seleccionar fila", ShowDetails: "Mostrar detalles",
	ChooseFiles:     "Elija un archivo o suéltelo aquí",
	FileTooLarge:    func(name, limit string) string { return name + " es mayor que " + limit },
	FileNotAccepted: func(name string) string { return name + " no es de un tipo aceptado" },
	MainNavigation:  "Principal", Breadcrumb: "Ruta de navegación", Sidebar: "Barra lateral",
	Notifications: func(unread int) string {
		switch unread {
		case 0:
			return "Notificaciones"
		case 1:
			return "Notificaciones, 1 sin leer"
		}
		return "Notificaciones, " + strconv.Itoa(unread) + " sin leer"
	},
}
