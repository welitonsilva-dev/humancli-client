package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/weliton/humancli-client/internal/config"
	"github.com/weliton/humancli-client/internal/session"
	"github.com/weliton/humancli-client/internal/stream"
)

const version = "0.1.0"

// ── Paleta de cores (espelho do site) ────────────────────────────────────────

var (
	green       = lipgloss.Color("#39d353")
	greenDim    = lipgloss.Color("#1d5c28")
	greenDark   = lipgloss.Color("#0f2a12")
	bg          = lipgloss.Color("#0a0a0a")
	bgHeader    = lipgloss.Color("#0d0d0d")
	border      = lipgloss.Color("#1a1a1a")
	textPrimary = lipgloss.Color("#e0e0e0")
	textMuted   = lipgloss.Color("#4a4a4a")
	textDimmer  = lipgloss.Color("#2a2a2a")
	codeColor   = lipgloss.Color("#39d353")
)

// ── Estilos ───────────────────────────────────────────────────────────────────

var (
	styleLogo = lipgloss.NewStyle().
			Foreground(green).
			Bold(true)

	styleLogoSuffix = lipgloss.NewStyle().
			Foreground(greenDim)

	styleHeader = lipgloss.NewStyle().
			Background(bgHeader).
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(border).
			PaddingLeft(2).
			PaddingRight(2).
			PaddingTop(1).
			PaddingBottom(1)

	stylePromptSym = lipgloss.NewStyle().
			Foreground(greenDim)

	stylePromptUser = lipgloss.NewStyle().
			Foreground(green)

	styleUserMsg = lipgloss.NewStyle().
			Foreground(textPrimary)

	styleStepOk = lipgloss.NewStyle().
			Foreground(greenDim)

	styleStepIcon = lipgloss.NewStyle().
			Foreground(green)

	styleStepDetail = lipgloss.NewStyle().
			Foreground(textMuted).
			PaddingLeft(4)

	styleStepError = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#c0392b"))

	styleFinalMsg = lipgloss.NewStyle().
			Foreground(textPrimary).
			BorderLeft(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(greenDim).
			PaddingLeft(1)

	styleDivider = lipgloss.NewStyle().
			Foreground(border)

	styleStatusBar = lipgloss.NewStyle().
			Background(bgHeader).
			Foreground(textDimmer).
			PaddingLeft(2).
			PaddingRight(2)

	styleStatusOnline = lipgloss.NewStyle().
				Foreground(green)

	styleStatusSession = lipgloss.NewStyle().
				Foreground(greenDim)

	styleInputArea = lipgloss.NewStyle().
			Background(bgHeader).
			BorderTop(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(border).
			PaddingLeft(1).
			PaddingRight(1)

	styleBadge = lipgloss.NewStyle().
			Foreground(greenDim).
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("#1a3a1e")).
			PaddingLeft(1).
			PaddingRight(1)

	styleBadgeActive = styleBadge.Copy().
				Foreground(green)
)

// ── Tipos de mensagem ─────────────────────────────────────────────────────────

type eventMsg stream.Event
type errMsg error
type streamDoneMsg struct{}

// ── Entrada no histórico ──────────────────────────────────────────────────────

type Step struct {
	Tool   string
	Output string
	Error  string
}

type Entry struct {
	UserMsg string
	Steps   []Step
	Final   string
	Loading bool
}

// ── Model ─────────────────────────────────────────────────────────────────────

type model struct {
	width     int
	height    int
	viewport  viewport.Model
	textarea  textarea.Model
	spinner   spinner.Model
	history   []Entry
	cfg       *config.Config
	sessionID string
	client    *stream.Client
	ready     bool
	err       error
}

func initialModel() model {
	ta := textarea.New()
	ta.Placeholder = "sua tarefa aqui..."
	ta.Focus()
	ta.SetHeight(1)
	ta.CharLimit = 500
	ta.ShowLineNumbers = false
	ta.KeyMap.InsertNewline.SetEnabled(false)

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(green)

	cfg, _ := config.Load()
	sid, _ := session.Current()

	var client *stream.Client
	if cfg != nil {
		client = stream.New(cfg.ServerURL, cfg.APIKey, sid)
	}

	return model{
		textarea:  ta,
		spinner:   s,
		cfg:       cfg,
		sessionID: sid,
		client:    client,
	}
}

// ── Init ──────────────────────────────────────────────────────────────────────

func (m model) Init() tea.Cmd {
	return tea.Batch(
		textarea.Blink,
		m.spinner.Tick,
	)
}

// ── Update ────────────────────────────────────────────────────────────────────

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		headerH := 3
		inputH := 3
		statusH := 1
		vpH := m.height - headerH - inputH - statusH

		if !m.ready {
			m.viewport = viewport.New(m.width, vpH)
			m.ready = true
		} else {
			m.viewport.Width = m.width
			m.viewport.Height = vpH
		}
		m.textarea.SetWidth(m.width - 20)
		m.refreshViewport()

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit

		case tea.KeyCtrlN:
			id, err := session.New()
			if err == nil {
				m.sessionID = id
				if m.cfg != nil {
					m.client = stream.New(m.cfg.ServerURL, m.cfg.APIKey, id)
				}
				m.history = append(m.history, Entry{
					Final: "nova sessão iniciada: " + id,
				})
				m.refreshViewport()
			}

		case tea.KeyEnter:
			input := strings.TrimSpace(m.textarea.Value())
			if input == "" {
				break
			}
			m.textarea.Reset()

			if m.cfg == nil {
				m.history = append(m.history, Entry{
					UserMsg: input,
					Final:   "config não encontrada. execute: humancli init",
				})
				m.refreshViewport()
				break
			}

			// adiciona entrada com loading=true
			m.history = append(m.history, Entry{
				UserMsg: input,
				Loading: true,
			})
			m.refreshViewport()

			cmds = append(cmds, m.sendMessage(input))
		}

	case eventMsg:
		e := stream.Event(msg)
		if len(m.history) == 0 {
			break
		}
		last := &m.history[len(m.history)-1]

		switch e.Type {
		case "step":
			out := ""
			if e.Output != nil {
				if s, ok := e.Output.(string); ok {
					out = strings.TrimSpace(s)
				}
			}
			last.Steps = append(last.Steps, Step{
				Tool:   e.Tool,
				Output: out,
				Error:  e.Error,
			})
		case "final":
			last.Final = e.Message
			last.Loading = false
		case "error":
			last.Final = "erro: " + e.Error
			last.Loading = false
		}
		m.refreshViewport()

	case streamDoneMsg:
		// garante loading=false se não veio evento "final"
		if len(m.history) > 0 {
			m.history[len(m.history)-1].Loading = false
		}
		m.refreshViewport()

	case errMsg:
		if len(m.history) > 0 {
			m.history[len(m.history)-1].Final = "erro de conexão: " + msg.Error()
			m.history[len(m.history)-1].Loading = false
		}
		m.refreshViewport()

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)

		// força re-render do spinner no viewport
		if m.isLoading() {
			m.refreshViewport()
		}
	}

	// atualiza textarea
	var taCmd tea.Cmd
	m.textarea, taCmd = m.textarea.Update(msg)
	cmds = append(cmds, taCmd)

	// atualiza viewport
	var vpCmd tea.Cmd
	m.viewport, vpCmd = m.viewport.Update(msg)
	cmds = append(cmds, vpCmd)

	return m, tea.Batch(cmds...)
}

func (m *model) isLoading() bool {
	if len(m.history) == 0 {
		return false
	}
	return m.history[len(m.history)-1].Loading
}

// ── Envio de mensagem via goroutine ───────────────────────────────────────────

func (m model) sendMessage(msg string) tea.Cmd {
	return func() tea.Msg {
		eventCh := make(chan stream.Event, 32)
		go func() {
			_ = m.client.Send(msg, func(e stream.Event) {
				eventCh <- e
			})
			close(eventCh)
		}()

		// retorna primeiro evento e continua via Batch
		// na prática o BubbleTea não suporta streaming direto,
		// então usamos um canal para serializar
		return waitForEvents(eventCh)
	}
}

// waitForEvents lê o canal e retorna a sequência de comandos
func waitForEvents(ch <-chan stream.Event) tea.Msg {
	e, ok := <-ch
	if !ok {
		return streamDoneMsg{}
	}
	return eventMsg(e)
}

// drainCmd continua drenando o canal de eventos
func drainCmd(ch <-chan stream.Event) tea.Cmd {
	return func() tea.Msg {
		return waitForEvents(ch)
	}
}

// ── Renderização do histórico ─────────────────────────────────────────────────

func (m *model) refreshViewport() {
	if !m.ready {
		return
	}

	var sb strings.Builder

	for i, entry := range m.history {
		if i > 0 {
			sb.WriteString("\n")
			sb.WriteString(styleDivider.Render(strings.Repeat("─", m.width-4)))
			sb.WriteString("\n\n")
		}

		// prompt line
		if entry.UserMsg != "" {
			sb.WriteString(stylePromptSym.Render("root@humancli ~ "))
			sb.WriteString(stylePromptUser.Render("$"))
			sb.WriteString("\n")
			sb.WriteString(styleUserMsg.Render(entry.UserMsg))
			sb.WriteString("\n")
		}

		// steps
		for _, step := range entry.Steps {
			if step.Error != "" {
				sb.WriteString("  ")
				sb.WriteString(styleStepError.Render("✗ " + step.Tool + " — " + step.Error))
			} else {
				sb.WriteString("  ")
				sb.WriteString(styleStepIcon.Render("✓ "))
				sb.WriteString(styleStepOk.Render(step.Tool))
				if step.Output != "" {
					sb.WriteString("\n")
					for _, line := range strings.Split(step.Output, "\n") {
						sb.WriteString(styleStepDetail.Render(line))
						sb.WriteString("\n")
					}
					continue
				}
			}
			sb.WriteString("\n")
		}

		// loading spinner
		if entry.Loading {
			sb.WriteString("\n  ")
			sb.WriteString(m.spinner.View())
			sb.WriteString(styleStepOk.Render(" agente pensando..."))
			sb.WriteString("\n")
		}

		// mensagem final
		if entry.Final != "" {
			sb.WriteString("\n")
			sb.WriteString(styleFinalMsg.Render(entry.Final))
			sb.WriteString("\n")
		}
	}

	content := sb.String()
	m.viewport.SetContent(content)
	m.viewport.GotoBottom()
}

// ── View ──────────────────────────────────────────────────────────────────────

func (m model) View() string {
	if !m.ready {
		return ""
	}

	// Header
	logo := styleLogo.Render("human") + styleLogoSuffix.Render("cli")
	badges := lipgloss.JoinHorizontal(lipgloss.Top,
		styleBadgeActive.Render("online"),
		" ",
		styleBadge.Render("react loop"),
		" ",
		styleBadge.Render("go"),
	)
	headerContent := lipgloss.JoinHorizontal(
		lipgloss.Center,
		logo,
		strings.Repeat(" ", max(1, m.width-20)),
		badges,
	)
	header := styleHeader.Width(m.width).Render(headerContent)

	// Viewport (histórico)
	vp := m.viewport.View()

	// Input area
	promptSym := stylePromptUser.Render("root@humancli ~ $ ")
	inputLine := styleInputArea.Width(m.width).Render(
		promptSym + m.textarea.View(),
	)

	// Status bar
	sessionPart := "sessão: " + styleStatusSession.Render(m.sessionID)
	hints := styleStatusBar.Render("ctrl+n · nova sessão   ctrl+c · sair")
	onlinePart := styleStatusOnline.Render("● online")
	if m.cfg == nil {
		onlinePart = styleStepError.Render("● config ausente")
	}

	gap := m.width - lipgloss.Width(sessionPart) - lipgloss.Width(hints) - lipgloss.Width(onlinePart) - 4
	if gap < 1 {
		gap = 1
	}

	statusBar := styleStatusBar.Width(m.width).Render(
		sessionPart +
			strings.Repeat(" ", gap/2) +
			hints +
			strings.Repeat(" ", gap-gap/2) +
			onlinePart,
	)

	return lipgloss.JoinVertical(lipgloss.Left,
		header,
		vp,
		inputLine,
		statusBar,
	)
}

// ── Main ──────────────────────────────────────────────────────────────────────

func main() {
	args := os.Args[1:]

	if len(args) > 0 {
		switch args[0] {
		case "init":
			cmdInit()
			return
		case "new":
			cmdNew()
			return
		case "version", "--version", "-v":
			fmt.Printf("humancli v%s\n", version)
			return
		case "health":
			cmdHealth()
			return
		case "help", "--help", "-h":
			printHelp()
			return
		}
		// Se passou mensagem direto, ainda suporta modo legado
		message := strings.Join(args, " ")
		cmdRunLegacy(message)
		return
	}

	// Modo TUI interativo
	p := tea.NewProgram(
		initialModel(),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ── Comandos legados (sem TUI) ────────────────────────────────────────────────

func cmdInit() {
	// igual ao original — omitido por brevidade, cole o seu aqui
	fmt.Println("use: humancli init (mesma lógica anterior)")
}

func cmdNew() {
	id, err := session.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	fmt.Println("nova sessão:", id)
}

func cmdHealth() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	client := stream.New(cfg.ServerURL, cfg.APIKey, "")
	ok, status, err := client.Health()
	if err != nil {
		fmt.Printf("  offline — %v\n", err)
		os.Exit(1)
	}
	if ok {
		fmt.Printf("  online — %s\n  status: %s\n", cfg.ServerURL, status)
	} else {
		fmt.Printf("  degradado — status: %s\n", status)
		os.Exit(1)
	}
}

func cmdRunLegacy(message string) {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	sid, _ := session.Current()
	client := stream.New(cfg.ServerURL, cfg.APIKey, sid)
	fmt.Println()
	_ = client.Send(message, func(e stream.Event) {
		switch e.Type {
		case "step":
			if e.Error != "" {
				fmt.Printf("  ✗ %s — %s\n", e.Tool, e.Error)
			} else {
				fmt.Printf("  ✓ %s\n", e.Tool)
			}
		case "final":
			fmt.Println()
			fmt.Println(e.Message)
		case "error":
			fmt.Fprintln(os.Stderr, "erro:", e.Error)
		}
	})
	fmt.Println()
}

func printHelp() {
	fmt.Printf(`humancli v%s — agente de linguagem natural para o terminal

Uso:
  humancli                       abre a TUI interativa
  humancli init                  configura o servidor e API key
  humancli new                   inicia uma nova conversa
  humancli "sua mensagem"        envia um comando (modo legado)
  humancli health                verifica o servidor
  humancli version               exibe a versão
`, version)
}
