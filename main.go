package main

// These imports will be used later on the tutorial. If you save the file
// now, Go might complain they are unused, but that's fine.
// You may also need to run `go mod tidy` to download bubbletea and its
// dependencies.
import (
	"fmt"
	"log"
	"os"

	"net/http"
	_ "net/http/pprof"

	tea "charm.land/bubbletea/v2"
	"github.com/thomasmckinstry/ouevre/Views"
	database "github.com/thomasmckinstry/ouevre/db"
	"github.com/thomasmckinstry/ouevre/models"
	"github.com/thomasmckinstry/ouevre/utils"
	"golang.org/x/term"
)

var (
	width  int
	height int
)

const (
	home int = iota
	add
	work
	confirm
	viewsCount
)

type model struct {
	cursor        int
	homeModel     *views.HomeModel
	addModel      *views.AddModel
	workPageModel *views.WorkPageModel
	confirmModel  *views.ConfirmModel
}

func initialModel() model {
	homeAddr := views.InitialHome(width, height)
	addAddr := views.InitialAddModel(width, height)
	workAddr := views.InitialWorkPage(width, height)
	confirmAddr := views.InitialConfirmModel(width, height)
	return model{
		confirmModel:  confirmAddr,
		homeModel:     homeAddr,
		addModel:      addAddr,
		workPageModel: workAddr,
		cursor:        home,
	}
}

func (m *model) Init() tea.Cmd {
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds tea.Cmd
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case models.ConfirmationMsg:
		utils.DebugLog("Got confirm msg: ", msg)
		m.cursor = utils.ConfirmPage
		_, cmd = m.confirmModel.Update(msg)
	case models.DeleteWorkMsg:
		_, cmd = m.homeModel.Update(msg)
	case models.NewWorkMsg:
		_, cmd = m.homeModel.Update(msg)
	case models.WorkDetails:
		_, cmd = m.workPageModel.Update(msg)
	case models.ViewMsg:
		utils.DebugLog("Main got ViewMsg: ", msg)
		m.addModel, _ = m.addModel.Update(msg)
		m.cursor = int(msg)
	case tea.WindowSizeMsg:
		switch m.cursor {
		case home:
			_, cmd = m.homeModel.Update(msg)
		case work:
			_, cmd = m.workPageModel.Update(msg)
		case add:
			_, cmd = m.addModel.Update(msg)
		}
		cmds = tea.Batch(cmds, cmd)
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		default:
			switch m.cursor {
			case home:
				_, cmd = m.homeModel.Update(msg)
			case add:
				_, cmd = m.addModel.Update(msg)
			case work:
				_, cmd = m.workPageModel.Update(msg)
			case confirm:
				_, cmd = m.confirmModel.Update(msg)
			}
			cmds = tea.Batch(cmds, cmd)
		}
	}

	return m, cmds
}

func (m *model) View() tea.View {
	var view tea.View
	switch m.cursor {
	case home:
		view = m.homeModel.View()
	case add:
		view = m.addModel.View()
	case work:
		view = m.workPageModel.View()
	case confirm:
		view = m.confirmModel.View()
	}

	// Send the UI for rendering
	return view
}

func main() {
	var err error
	width, height, err = term.GetSize(1)
	utils.CheckError("Failed to get terminal size: ", err)

	utils.DirectoryPath = "/home/" + os.Getenv("USER") + "/ouevre/"

	// Sets up logging, and uses the example config instead of the real one.
	// This will allow us to use a database in the dev repo for testing purposes.
	if len(os.Getenv("DEBUG")) > 0 {
		utils.ReadConfig("example_config.yaml")
		f, err := tea.LogToFile(utils.DirectoryPath+"debug.log", "debug")
		utils.CheckError("Failed to set up debug logging: ", err)
		defer func() {
			err = f.Close()
			utils.CheckError("Failed to close debug.log: ", err)
		}()
	} else {
		utils.ReadConfig(utils.DirectoryPath + "config.yaml")
	}

	if len(os.Getenv("PPROF")) > 0 {
		go func() {
			log.Println(http.ListenAndServe("localhost:6060", nil))
		}()
	}

	client := database.GetClient()
	client.SetStatuses(utils.Config.StatusOptions)
	client.SetMediums(utils.Config.MediaOptions)

	utils.SetupMediums(client.GetMediums())
	utils.SetupStatuses(client.GetStatuses())

	mainModel := initialModel()
	program := tea.NewProgram(&mainModel)
	if _, err := program.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
