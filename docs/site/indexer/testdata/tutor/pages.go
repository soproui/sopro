package main

var catalog = []part{
	{"start", "Start", "Where to begin.", []entry{
		{id: "home", path: "/", title: "Home", summary: "What it is.", render: home},
		{id: "button", path: "/ui/button", title: "Button", summary: "Variants and sizes.", render: buttonPage, category: "actions"},
	}},
	{"learn", "Learn", "Lessons.", []entry{
		{id: "forms", path: "/learn/forms", title: "6. Forms", summary: "A field and a check.", render: lessonForms},
	}},
}

func home() ui.Component {
	return page("Sopro", "An interface written in `Go`.",
		prose("Text before any section."),
		section("What you get",
			list("One  file.", "No `JavaScript` to write."),
			section("Inside", prose("A section in a section.")),
		),
		further("button"),
	)
}

func further(ids ...string) ui.Component {
	return section("Go further", cards(byID(ids...)))
}

func buttonPage() ui.Component {
	count := reactive.NewSignal(0)
	body := []ui.Component{
		buttonPlayground(),
		section("Use", example(ui.Button("Not searched"), `ui.Button("Not searched")`)),
	}
	body = append(body, section("Use", props("Button",
		prop{"Variant(v)", "`ui.Primary` for the main action."},
		prop{name: "OnClick(fn)", desc: "Called on click."},
	)))
	return page("Button", "A native button.", body...)
}

func buttonPlayground() ui.Component {
	k := newKnobs()
	return section("Playground", playground(k), shared())
}

func shared() ui.Component { return prose("Written by a function of the tutor.") }

func lessonForms() ui.Component {
	return lesson(6, "Forms", "A field, a control and a check.",
		section("Não é só inglês", prose("Ação")),
		ui.VBox(section("Wrapped", prose("No address of its own."))),
	)
}
