// Package ptbr is the Brazilian Portuguese locale: the texts of the
// components, dates as 21/03/2026, numbers as 1.234,56 and R$ as the
// currency. An application that does not import it does not ship it.
//
//	ui.SetLocale(&ptbr.Locale)
package ptbr

import (
	"strconv"

	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
)

// Workspace are the texts of admin.Workspace about unsaved work:
//
//	ws := admin.NewWorkspace().Texts(ptbr.Workspace)
var Workspace = admin.WorkspaceTexts{
	Unsaved:      "não salvo",
	CloseUnsaved: "Fechar sem salvar?",
	UnsavedIn:    func(title string) string { return title + " tem alterações que não foram salvas." },
	UnsavedCount: func(n int) string { return strconv.Itoa(n) + " telas têm alterações que não foram salvas." },
}

// Locale is Brazilian Portuguese.
var Locale = ui.Locale{
	Date: ui.DateLocale{
		Months:   [12]string{"Janeiro", "Fevereiro", "Março", "Abril", "Maio", "Junho", "Julho", "Agosto", "Setembro", "Outubro", "Novembro", "Dezembro"},
		Weekdays: [7]string{"Dom", "Seg", "Ter", "Qua", "Qui", "Sex", "Sáb"},
		DayNames: [7]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"},
		Order:    "dmy", Sep: "/",
		Open: "Escolher data", Previous: "Mês anterior", Next: "Próximo mês",
	},
	Decimal: ",", Group: ".", Currency: "R$",
	Close: "Fechar", Dismiss: "Dispensar", Confirm: "Confirmar", Cancel: "Cancelar", Clear: "Limpar",
	Resize:     "Redimensionar",
	ColorShade: "Saturação e brilho", ColorHue: "Matiz", ColorCode: "Código da cor",
	Loading:       "Carregando",
	ShowPassword:  "Mostrar a senha",
	TypeToConfirm: func(name string) string { return "Digite " + name + " para confirmar" },
	Retry:         "Tentar de novo",
	LogLevels:     [4]string{"Informação", "Aviso", "Erro", "Depuração"},
	LogToEnd:      "Ir para o fim",
	LogNewLines: func(n int) string {
		if n == 1 {
			return "1 linha nova"
		}
		return strconv.Itoa(n) + " linhas novas"
	},
	Copy: "Copiar", Copied: "Copiado",
	ChooseTime: "Escolher horário", DatePart: "Data", TimePart: "Hora",
	NoResults:  "Nenhum resultado",
	Remove:     func(label string) string { return "Remover " + label },
	Pagination: "Paginação", PreviousPage: "Página anterior", NextPage: "Próxima página",
	PageOf: func(page, pages int) string {
		return "Página " + strconv.Itoa(page) + " de " + strconv.Itoa(pages)
	},
	FilterColumn: func(title string) string { return "Filtrar " + title },
	ColumnMenu:   func(title string) string { return "Opções de " + title },
	FilterApply:  "Filtrar", FilterCondition: "Condição", FilterValue: "Valor", FilterUpTo: "Até", FilterAny: "Qualquer",
	TextConditions:   [5]string{"Contém", "Começa com", "Termina com", "É igual a", "Não contém"},
	NumberConditions: [6]string{"É igual a", "No mínimo", "Maior que", "No máximo", "Menor que", "Entre"},
	SortAscending:    "Ordem crescente", SortDescending: "Ordem decrescente",
	PinToStart: "Fixar no início", PinToEnd: "Fixar no fim", Unpin: "Soltar", HideColumn: "Ocultar a coluna",
	GroupHint: "Arraste o título de uma coluna para cá para agrupar por ela", GroupByColumn: "Agrupar por esta coluna", Ungroup: "Parar de agrupar por esta coluna",
	EditRow: "Editar a linha", SaveRow: "Salvar",
	FirstPage: "Primeira página", LastPage: "Última página", ItemsPerPage: "itens por página",
	PageNumber: func(page int) string { return "Página " + strconv.Itoa(page) },
	ItemsOf: func(from, to, total int) string {
		if total == 0 {
			return "Nenhum item"
		}
		return strconv.Itoa(from) + " - " + strconv.Itoa(to) + " de " + strconv.Itoa(total) + " itens"
	},
	LoadMore:    "Carregar mais",
	CloseOthers: "Fechar as outras", CloseAll: "Fechar todas",
	StepDone: "concluída", StepInvalid: "requer atenção",
	SelectAllRows: "Selecionar todas as linhas", SelectRow: "Selecionar linha", ShowDetails: "Mostrar detalhes",
	ChooseFiles:     "Escolha um arquivo ou solte-o aqui",
	FileTooLarge:    func(name, limit string) string { return name + " é maior que " + limit },
	FileNotAccepted: func(name string) string { return name + " não é de um tipo aceito" },
	MainNavigation:  "Principal", Breadcrumb: "Trilha de navegação", Sidebar: "Barra lateral",
	Notifications: func(unread int) string {
		switch unread {
		case 0:
			return "Notificações"
		case 1:
			return "Notificações, 1 não lida"
		}
		return "Notificações, " + strconv.Itoa(unread) + " não lidas"
	},
}
