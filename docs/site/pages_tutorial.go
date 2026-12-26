//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// The tutorial builds a task list in six steps. Each step runs here: the
// components below are the ones the code beside them describes.

type task struct {
	ID    int
	Title string
	Done  bool
}

func seedTasks() *reactive.Signal[[]task] {
	return reactive.NewSignalFunc([]task{
		{1, "Read the tutorial", true},
		{2, "Build something", false},
	}, nil)
}

// taskRow is one task with its two actions.
func taskRow(tasks *reactive.Signal[[]task], t task) ui.Component {
	title := ui.Text(t.Title)
	toggle := "Mark " + t.Title + " as done"
	if t.Done {
		title.Muted().Class("doc-done")
		toggle = "Mark " + t.Title + " as not done"
	}
	return ui.HBox(
		title,
		ui.Spacer(),
		ui.Button(map[bool]string{false: "Done", true: "Undo"}[t.Done]).Size(ui.Small).Label(toggle).OnClick(func() {
			tasks.Update(func(all []task) []task {
				out := append([]task(nil), all...)
				for i := range out {
					if out[i].ID == t.ID {
						out[i].Done = !out[i].Done
					}
				}
				return out
			})
		}),
		ui.IconButton(icons.Trash()).Label("Remove "+t.Title).Variant(ui.Ghost).Size(ui.Small).OnClick(func() {
			tasks.Update(func(all []task) []task {
				var out []task
				for _, other := range all {
					if other.ID != t.ID {
						out = append(out, other)
					}
				}
				return out
			})
		}),
	).Gap(8).Align(ui.AlignCenter).Class("doc-task")
}

func taskList(tasks *reactive.Signal[[]task]) ui.Component {
	return ui.VBox(core.For(tasks, func(t task) int { return t.ID }, func(t task) ui.Component {
		return taskRow(tasks, t)
	})).Gap(6)
}

// taskForm adds a task. next numbers the tasks it creates.
func taskForm(tasks *reactive.Signal[[]task]) ui.Component {
	form := ui.NewForm()
	title := ui.NewField(form, "title", "", ui.Required[string]("Say what has to be done"))
	next := 100
	return form.View(func(done func(error)) {
		next++
		tasks.Update(func(all []task) []task {
			return append(append([]task(nil), all...), task{ID: next, Title: title.Get()})
		})
		done(nil)
		title.Init("") // ready for the next one
	},
		ui.Input(title).Label("New task").Required().Attr("data-testid", "task-title"),
		ui.HBox(ui.SubmitButton(form, "Add task")),
	)
}

func remaining(sc *reactive.Scope, tasks *reactive.Signal[[]task]) reactive.Value[int] {
	return reactive.NewComputed(sc, func() int {
		n := 0
		for _, t := range tasks.Get() {
			if !t.Done {
				n++
			}
		}
		return n
	}, tasks)
}

func tutorialPage() ui.Component {
	count := reactive.NewSignal(0)
	listed := seedTasks()
	edited := seedTasks()
	return page("Tutorial: a task list",
		"Six steps from an empty directory to a small application: state, a list, a form, a derived value and a build. Every step runs on this page.",
		section("1. Create the application",
			code(`
go install github.com/soproui/sopro/cmd/sopro@v0.3.0

sopro new tasks
cd tasks
sopro dev`),
			prose("`sopro new` writes `main.go`, `go.mod` and a `.gitignore`. `sopro dev` builds, serves `http://127.0.0.1:8080` and reloads the page when you save. Everything below goes into `main.go`."),
		),
		section("2. State is a signal",
			prose("A signal holds a value. Components that show it are updated when it changes, and nothing else is: there is no render function that runs again."),
			example(
				ui.HBox(
					ui.Button("Increment").Variant(ui.Primary).OnClick(func() { count.Set(count.Get() + 1) }),
					ui.TextValue(count),
				).Gap(12).Align(ui.AlignCenter).Attr("data-testid", "tutorial-counter"),
				`
func App() ui.Component {
    count := reactive.NewSignal(0)
    return ui.HBox(
        ui.Button("Increment").Variant(ui.Primary).OnClick(func() {
            count.Set(count.Get() + 1)
        }),
        ui.TextValue(count), // follows the signal
    ).Gap(12).Align(ui.AlignCenter)
}`),
		),
		section("3. A list follows a signal of rows",
			prose("`core.For` keeps one component per item, found by its key. When the slice changes, new keys are mounted, missing ones are removed and the rest are moved, not built again."),
			example(
				ui.Box(taskList(listed)).Attr("data-testid", "tutorial-list"),
				`
type Task struct {
    ID    int
    Title string
    Done  bool
}

tasks := reactive.NewSignalFunc([]Task{
    {1, "Read the tutorial", true},
    {2, "Build something", false},
}, nil) // a slice is not comparable: nil means "every Set is a change"

func TaskList(tasks *reactive.Signal[[]Task]) ui.Component {
    return ui.VBox(core.For(tasks,
        func(t Task) int { return t.ID },                         // the key
        func(t Task) ui.Component { return TaskRow(tasks, t) },   // one row
    )).Gap(6)
}

func TaskRow(tasks *reactive.Signal[[]Task], t Task) ui.Component {
    return ui.HBox(
        ui.Text(t.Title),
        ui.Spacer(),
        ui.Button("Done").Size(ui.Small).OnClick(func() {
            tasks.Update(func(all []Task) []Task {
                out := append([]Task(nil), all...) // a new slice, not a change in place
                for i := range out {
                    if out[i].ID == t.ID {
                        out[i].Done = !out[i].Done
                    }
                }
                return out
            })
        }),
        ui.IconButton(icons.Trash()).Label("Remove " + t.Title).OnClick(func() { /* filter it out */ }),
    ).Gap(8).Align(ui.AlignCenter)
}`),
			prose("An item whose value changed is rendered again in place, so a row is a plain function of its task. An icon button has no text: `Label` gives it a name."),
		),
		section("4. A form adds to the list",
			prose("A form owns its fields. A control shows a field, with its label, its message and the required mark; submitting validates everything and moves focus to the first problem."),
			core.Func(func(ctx *core.Context) ui.Component {
				left := remaining(ctx.Scope(), edited)
				return example(
					ui.VBox(
						taskForm(edited),
						taskList(edited),
						ui.TextFunc(left, func(n int) string {
							if n == 1 {
								return "1 task left"
							}
							return strconv.Itoa(n) + " tasks left"
						}).Muted().Attr("data-testid", "tutorial-left"),
					).Gap(16).Attr("data-testid", "tutorial-app"),
					`
func TaskForm(tasks *reactive.Signal[[]Task]) ui.Component {
    form := ui.NewForm()
    title := ui.NewField(form, "title", "", ui.Required[string]("Say what has to be done"))
    next := 100
    return form.View(func(done func(error)) {
        next++
        tasks.Update(func(all []Task) []Task {
            return append(append([]Task(nil), all...), Task{ID: next, Title: title.Get()})
        })
        done(nil)      // done(err) would show the error on the form
        title.Init("") // ready for the next one
    },
        ui.Input(title).Label("New task").Required(),
        ui.HBox(ui.SubmitButton(form, "Add task")),
    )
}`)
			}),
			prose("Try to add an empty task: the message appears and the field takes focus. Nothing was written for that."),
		),
		section("5. A derived value",
			prose("The line under the list above is a computed value: it is calculated from the tasks and recalculated when they change. A computed value names what it depends on, and belongs to a scope, which releases it when the component leaves the page."),
			code(`
func App() ui.Component {
    return core.Func(func(ctx *core.Context) ui.Component {
        tasks := reactive.NewSignalFunc([]Task(nil), nil)
        left := reactive.NewComputed(ctx.Scope(), func() int {
            n := 0
            for _, t := range tasks.Get() {
                if !t.Done {
                    n++
                }
            }
            return n
        }, tasks) // recalculated when tasks changes

        return ui.VBox(
            ui.Heading("Tasks").Level(1),
            TaskForm(tasks),
            TaskList(tasks),
            ui.TextFunc(left, func(n int) string { return strconv.Itoa(n) + " left" }).Muted(),
        ).Gap(16).Padding(24)
    })
}

func main() {
    root, _ := dom.Query("#app")
    core.Mount(root, App())
    select {} // keep the program alive to receive events
}`),
			prose("`core.Func` gives a component its context: the scope for computed values and effects, and `OnCleanup` for anything else that must be released."),
		),
		section("6. Build it and see what it weighs",
			code(`
sopro build -precompress   # dist/ with hashed assets, plus .br and .gz copies
sopro size                 # what the browser downloads, per file
sopro audit                # dist/ holds only what Sopro generates`),
			prose("`dist/` is static and can be served by anything. From here: give the application pages with the router, load the tasks from a server, and put it inside an admin shell."),
			ui.HBox(
				ui.Button("Routing").OnClick(func() { navigate("/routing") }),
				ui.Button("Data and JSON").OnClick(func() { navigate("/data") }),
				ui.Button("Admin kit").OnClick(func() { navigate("/ui/admin") }),
			).Gap(8).Wrap(),
		),
	)
}
