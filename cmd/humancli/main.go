package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/weliton/humancli-client/internal/config"
	"github.com/weliton/humancli-client/internal/session"
	"github.com/weliton/humancli-client/internal/stream"
)

const version = "0.1.0"

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printHelp()
		return
	}

	switch args[0] {
	case "init":
		cmdInit()
	case "new":
		cmdNew()
	case "version", "--version", "-v":
		fmt.Printf("humancli v%s\n", version)
	case "health":
		cmdHealth()
	case "help", "--help", "-h":
		printHelp()
	default:
		// tudo que não é comando vira mensagem ao agente
		message := strings.Join(args, " ")
		cmdRun(message)
	}
}

// cmdInit configura o cliente interativamente.
func cmdInit() {
	fmt.Println("Configurando humancli...")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("URL do servidor [http://localhost:8081]: ")
	serverURL, _ := reader.ReadString('\n')
	serverURL = strings.TrimSpace(serverURL)
	if serverURL == "" {
		serverURL = "http://localhost:8081"
	}

	fmt.Print("API Key: ")
	apiKey, _ := reader.ReadString('\n')
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "API Key não pode ser vazia.")
		os.Exit(1)
	}

	sessionID, err := session.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao gerar session: %v\n", err)
		os.Exit(1)
	}

	cfg := &config.Config{
		ServerURL: serverURL,
		APIKey:    apiKey,
		SessionID: sessionID,
	}

	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao salvar config: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("Configuração salva em ~/.humancli/config.json")
	fmt.Printf("Sessão iniciada: %s\n", sessionID)
	fmt.Println()
	fmt.Println("Pronto! Use:")
	fmt.Println(`  humancli "cria a pasta projeto"`)
	fmt.Println(`  humancli "lista os arquivos aqui"`)
}

// cmdNew inicia uma nova conversa zerando o session_id.
func cmdNew() {
	id, err := session.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao criar sessão: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Nova sessão iniciada: %s\n", id)
	fmt.Println("O agente não lembrará mais da conversa anterior.")
}

// cmdRun envia a mensagem ao servidor e exibe os eventos em tempo real.
func cmdRun(message string) {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	sessionID, err := session.Current()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao carregar sessão: %v\n", err)
		os.Exit(1)
	}

	client := stream.New(cfg.ServerURL, cfg.APIKey, sessionID)

	fmt.Println()

	err = client.Send(message, func(event stream.Event) {
		switch event.Type {
		case "step":
			if event.Error != "" {
				fmt.Printf("  ✗ %s — %s\n", event.Tool, event.Error)
			} else {
				fmt.Printf("  ✓ %s\n", event.Tool)
				if event.Output != nil {
					// exibe output apenas se for string e não vazio
					if out, ok := event.Output.(string); ok && strings.TrimSpace(out) != "" {
						for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
							fmt.Printf("    %s\n", line)
						}
					}
				}
			}
		case "final":
			fmt.Println()
			fmt.Println(event.Message)
		case "error":
			fmt.Fprintf(os.Stderr, "\nErro: %s\n", event.Error)
		}
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "\nErro de conexão: %v\n", err)
		fmt.Fprintln(os.Stderr, "Verifique se o servidor está rodando e a URL está correta.")
		os.Exit(1)
	}

	fmt.Println()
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
		fmt.Printf("  servidor: %s\n", cfg.ServerURL)
		os.Exit(1)
	}

	if ok {
		fmt.Printf("  online — %s\n", cfg.ServerURL)
		fmt.Printf("  status: %s\n", status)
	} else {
		fmt.Printf("  degradado — status: %s\n", status)
		fmt.Printf("  servidor: %s\n", cfg.ServerURL)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Printf(`humancli v%s — agente de linguagem natural para o terminal

Uso:
  humancli init                  configura o servidor e API key
  humancli new                   inicia uma nova conversa
  humancli "sua mensagem"        envia um comando ao agente
  humancli health                verifica se o servidor está online
  humancli version               exibe a versão

Exemplos:
  humancli "cria a pasta projeto"
  humancli "lista os arquivos aqui"
  humancli "cria um README dentro de projeto"
  humancli "sobe o docker do projeto"

O agente lembra o contexto entre comandos na mesma sessão.
Use 'humancli new' para começar uma conversa do zero.

Config: ~/.humancli/config.json
`, version)
}
