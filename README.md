# humancli-client

> Interface de linha de comando para o [humancli-server](https://github.com/welitonsilva-dev/humancli-server).
> Escreva comandos em linguagem natural e veja o agente agir em tempo real.

```bash
humancli "cria a pasta projeto e um README dentro"
```
```
  ✓ fs_mkdir
  ✓ fs_touch
    /projeto/README.md

Pasta 'projeto' criada com README.md.
```

---

## Sumário

- [O que é o humancli-client?](#o-que-é-o-humancli-client)
- [Ecossistema HumanCLI](#ecossistema-humancli)
- [Instalação](#instalação)
- [Configuração inicial](#configuração-inicial)
- [Comandos disponíveis](#comandos-disponíveis)
- [Sessões e contexto](#sessões-e-contexto)
- [Arquitetura interna](#arquitetura-interna)
- [Estrutura do projeto](#estrutura-do-projeto)
- [Para desenvolvedores](#para-desenvolvedores)
- [Pipeline de release](#pipeline-de-release)

---

## O que é o humancli-client?

O **humancli-client** é o ponto de entrada do usuário no ecossistema HumanCLI: um binário de linha de comando que recebe comandos em linguagem natural, os envia ao humancli-server via HTTP e exibe os resultados em tempo real conforme o agente age.

A comunicação com o servidor usa **Server-Sent Events (SSE)** — a cada iteração do loop ReAct no servidor, um evento é emitido e o cliente o exibe imediatamente, sem esperar o ciclo terminar. O usuário vê o agente trabalhando em tempo real: qual tool foi chamada, o resultado, e ao final a resposta consolidada em linguagem natural.

---

## Ecossistema HumanCLI

| Projeto | Papel |
|---|---|
| [humancli-server](https://github.com/welitonsilva-dev/humancli-server) | Núcleo. Hospeda o LLM, registra tools e plugins, executa o loop ReAct. |
| [humancli-plugins](https://github.com/welitonsilva-dev/humancli-plugins) | Plugins externos. Cada subpasta é uma tool que se integra ao servidor. |
| **humancli-client** | Este repositório. Interface CLI do usuário — ponto de entrada do ecossistema. |

---

## Instalação

### Linux

```bash
curl -fsSL https://raw.githubusercontent.com/weliton/humancli-client/main/installers/linux/install.sh | sh
```

O script de instalação detecta automaticamente a arquitetura da máquina (`amd64` ou `arm64`), busca a versão mais recente na API do GitHub, baixa o tarball correspondente e instala o binário em `/usr/local/bin`. Se a pasta não for gravável pelo usuário atual, usa `sudo` automaticamente.

**Dependências exigidas pelo instalador:** `curl` e `tar`.

---

### macOS

Baixe o arquivo `.tar.gz` para o seu chip na [página de releases](https://github.com/welitonsilva-dev/humancli-client/releases):

- **Apple Silicon (M1/M2/M3/M4):** `humancli-*-darwin-arm64.tar.gz`
- **Intel:** `humancli-*-darwin-amd64.tar.gz`

```bash
# Exemplo para Apple Silicon
tar -xzf humancli-*-darwin-arm64.tar.gz
sudo mv humancli-darwin-arm64 /usr/local/bin/humancli
humancli version
```

---

### Windows

1. Baixe `humancli-*-windows-amd64-installer.exe` na [página de releases](https://github.com/welitonsilva-dev/humancli-client/releases)
2. Execute o instalador (gerado com NSIS)
3. Abra um **novo** terminal (CMD ou PowerShell)
4. Execute `humancli init`

O instalador adiciona o `humancli` ao `PATH` do sistema automaticamente.

---

### Via go install (desenvolvedores)

```bash
go install github.com/weliton/humancli-client/cmd/humancli@latest
```

---

## Configuração inicial

Na primeira utilização, configure o cliente com o endereço do servidor e a API Key:

```bash
humancli init
```

```
Configurando humancli...

URL do servidor [http://localhost:8081]: http://meuservidor.com:8081
API Key: minha-chave-secreta
humancli v0.1.0 — agente de linguagem natural para o terminal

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
```

O comando `init` solicita dois dados:

- **URL do servidor** — endereço base do humancli-server. Padrão: `http://localhost:8081`
- **API Key** — chave de autenticação configurada no humancli-server via variável `API_KEY`

As configurações são salvas em `~/.humancli/config.json` com permissão `0600` (leitura/escrita apenas pelo dono). Um `session_id` é gerado automaticamente e salvo em `~/.humancli/session_id`.

---

## Comandos disponíveis

### `humancli "<mensagem>"` — Enviar comando ao agente

Envia qualquer texto em linguagem natural ao agente. O cliente conecta ao servidor via SSE e exibe cada iteração do loop em tempo real.

```bash
humancli "cria a pasta projeto"
humancli "lista os arquivos aqui"
humancli "cria um README dentro de projeto"
humancli "qual processo está usando a porta 3000?"
humancli "sobe o docker do projeto"
humancli "quais tools estão disponíveis?"
```

**Saída para uma execução com duas tools:**
```

  ✓ fs_mkdir
  ✓ fs_touch
    /projeto/README.md

Pasta 'projeto' criada com README.md dentro.

```

**Saída quando uma tool falha:**
```

  ✗ fs_mkdir — diretório já existe: /projeto

Não consegui criar a pasta — ela já existe no diretório atual.

```

---

### `humancli init` — Configurar o cliente

Inicia o assistente interativo de configuração. Solicita a URL do servidor e a API Key, gera um novo `session_id` e salva tudo em `~/.humancli/config.json`.

Pode ser executado novamente a qualquer momento para reconfigurar o cliente — por exemplo, ao mudar de servidor ou rotacionar a API Key.

---

### `humancli new` — Iniciar nova conversa

Gera um novo `session_id` e o salva em `~/.humancli/session_id`. A partir do próximo comando, o agente não terá acesso ao histórico da conversa anterior.

```bash
humancli new
# Nova sessão iniciada: cli-d9e2f441
# O agente não lembrará mais da conversa anterior.
```

Use este comando quando quiser começar uma tarefa completamente nova, sem que o contexto anterior influencie as respostas do agente.

---

### `humancli health` — Verificar status do servidor

Faz uma requisição `GET /health` ao servidor e exibe o status da conexão.

```bash
humancli health
#   online — http://localhost:8081
#   status: ok

# Se o servidor estiver offline:
#   offline — dial tcp: connection refused
#   servidor: http://localhost:8081
```

---

### `humancli version` — Exibir versão

```bash
humancli version
# humancli v0.1.0
```

Aliases aceitos: `--version`, `-v`.

---

### `humancli help` — Exibir ajuda

```bash
humancli help
```

Aliases aceitos: `--help`, `-h`. Também exibido quando `humancli` é executado sem argumentos.

---

## Sessões e contexto

O agente lembra o contexto entre comandos enquanto o `session_id` for o mesmo. Isso permite encadear ações naturalmente:

```bash
humancli "cria a pasta api"
#   ✓ fs_mkdir
# Pasta 'api' criada.

humancli "cria um main.go dentro dela"
#   ✓ fs_touch
# Arquivo 'api/main.go' criado.

humancli "lista o que tem na pasta api"
#   ✓ fs_list
#   api/main.go
# Encontrei 1 item em /api.
```

O agente sabe que "dentro dela" se refere à pasta `api` criada no comando anterior porque o histórico da sessão contém essa informação.

Para iniciar uma conversa do zero:

```bash
humancli new
# Nova sessão iniciada: cli-d9e2f441
# O agente não lembrará mais da conversa anterior.
```

### Onde o session_id é armazenado

O `session_id` ativo é salvo em `~/.humancli/session_id` com permissão `0600`. Ele é gerado com 8 bytes aleatórios via `crypto/rand` e prefixado com `cli-`:

```
cli-a3f8b21c9d4e5f6a
```

---

## Arquitetura interna

O cliente é composto por três módulos internos:

### `internal/config` — Configuração

Gerencia o arquivo `~/.humancli/config.json`, que armazena:

```json
{
  "server_url": "http://localhost:8081",
  "api_key": "supersecretkey",
  "session_id": "cli-a3f8b21c"
}
```

- `config.Load()` — carrega e valida a configuração. Retorna erro amigável se o arquivo não existir, orientando o usuário a rodar `humancli init`.
- `config.Save()` — persiste a configuração com permissão `0600`. Cria o diretório `~/.humancli/` com permissão `0700` se não existir.

---

### `internal/session` — Gerenciamento de sessão

Gerencia o arquivo `~/.humancli/session_id`:

- `session.Current()` — retorna o `session_id` ativo. Se não existir, gera um novo automaticamente.
- `session.New()` — gera um novo ID via `crypto/rand`, persiste em disco e retorna.
- `session.Clear()` — apaga o arquivo de sessão, forçando criação de novo ID no próximo comando.

A geração do ID usa `crypto/rand` (não `math/rand`) para garantir unicidade segura mesmo em ambientes de alta concorrência.

---

### `internal/stream` — Cliente SSE

Responsável pela comunicação com o humancli-server via HTTP e Server-Sent Events:

- `stream.New(serverURL, apiKey, sessionID)` — cria um cliente configurado
- `client.Send(message, onEvent)` — envia a mensagem ao endpoint `/v1/stream` e chama `onEvent` para cada evento SSE recebido. Bloqueia até receber um evento `final` ou `error`, ou até a conexão fechar.
- `client.Health()` — faz `GET /health` e retorna `(ok bool, status string, err error)`

**Formato dos eventos SSE consumidos:**

```
data: {"type":"step","tool":"fs_mkdir","output":"Diretório criado: /projeto","iteration":1}

data: {"type":"step","tool":"fs_touch","output":"Arquivo criado: /projeto/README.md","iteration":2}

data: {"type":"final","message":"Pasta 'projeto' criada com README.md.","iteration":3}
```

**Headers enviados em cada requisição:**

```
Content-Type:  application/json
X-API-Key:     <api_key>
Accept:        text/event-stream
```

**Tratamento de erros de autenticação:**

Se o servidor retornar `401 Unauthorized`, o cliente exibe uma mensagem específica orientando o usuário a reconfigurar:

```
API key inválida. Verifique humancli init
```

---

### `cmd/humancli/main.go` — Entrypoint

O entrypoint lê os argumentos de `os.Args[1:]` e despacha para a função correspondente:

| Argumento | Função |
|---|---|
| `init` | `cmdInit()` — configuração interativa |
| `new` | `cmdNew()` — nova sessão |
| `version`, `--version`, `-v` | imprime a versão |
| `health` | `cmdHealth()` — verifica status do servidor |
| `help`, `--help`, `-h` | `printHelp()` |
| qualquer outra coisa | `cmdRun(message)` — envia ao agente |

Tudo que não é um subcomando reconhecido é tratado como mensagem para o agente — incluindo strings com espaços quando passadas entre aspas ou como múltiplos argumentos (que são unidos com espaço).

---

## Estrutura do projeto

```
humancli-client/
├── cmd/
│   └── humancli/
│       └── main.go               — entrypoint: roteamento de subcomandos
├── internal/
│   ├── config/
│   │   └── config.go             — Load/Save de ~/.humancli/config.json
│   ├── session/
│   │   └── session.go            — Current/New/Clear do session_id em disco
│   └── stream/
│       └── stream.go             — cliente HTTP+SSE para /v1/stream e /health
├── installers/
│   ├── linux/
│   │   └── install.sh            — detecta arch, baixa release, instala em /usr/local/bin
│   ├── macos/
│   │   └── build_pkg.sh          — script para gerar .pkg macOS
│   └── windows/
│       └── installer.nsi         — script NSIS para gerar installer .exe Windows
├── .github/
│   └── workflows/
│       └── release.yml           — CI/CD: build cross-platform + publicação de release
├── Makefile                      — targets: build, install, release, clean
└── go.mod                        — módulo github.com/weliton/humancli-client
```

---

## Para desenvolvedores

### Build local

```bash
git clone https://github.com/weliton/humancli-client
cd humancli-client

# Compila o binário para o sistema atual
make build
# Gera: ./humancli

# Instala globalmente via go install
make install

# Compila para todos os sistemas em dist/
make release

# Remove binários gerados
make clean
```

### Alvos de cross-compilation (make release)

| Alvo | Arquivo gerado |
|---|---|
| Linux amd64 | `dist/humancli-linux-amd64` |
| macOS amd64 | `dist/humancli-darwin-amd64` |
| macOS arm64 | `dist/humancli-darwin-arm64` |
| Windows amd64 | `dist/humancli-windows-amd64.exe` |

### Variáveis de build

A versão é injetada em tempo de compilação via `ldflags`:

```makefile
LDFLAGS=-ldflags "-X main.version=$(VERSION)"
```

Para sobrescrever a versão no build local:

```bash
make build VERSION=0.2.0-dev
```

---

## Pipeline de release

O arquivo `.github/workflows/release.yml` define o pipeline de CI/CD que é disparado automaticamente quando uma tag `v*` é publicada no GitHub.

### Como criar uma release

```bash
git tag v0.2.0
git push --tags
```

### O que o pipeline faz

1. **Checkout** do repositório na tag publicada
2. **Setup do Go 1.21**
3. **Extração da versão** a partir do nome da tag (`v0.2.0` → `0.2.0`)
4. **Cross-compilation** para todos os alvos:
   - `linux/amd64`, `linux/arm64`
   - `darwin/amd64`, `darwin/arm64`
   - `windows/amd64`
5. **Empacotamento** em `.tar.gz` para Linux e macOS
6. **Instalação do NSIS** (Nullsoft Scriptable Install System) no runner Ubuntu
7. **Geração do installer `.exe`** para Windows usando o script `installers/windows/installer.nsi`, com substituição dinâmica da versão e do caminho do binário no script
8. **Publicação da release** no GitHub com todos os artefatos:
   - `humancli-*-windows-amd64-installer.exe`
   - `humancli-linux-amd64.tar.gz`
   - `humancli-linux-arm64.tar.gz`
   - `humancli-darwin-amd64.tar.gz`
   - `humancli-darwin-arm64.tar.gz`

O corpo da release é gerado automaticamente com instruções de instalação para cada plataforma.

---

## Configuração de arquivos em disco

O cliente mantém dois arquivos no diretório `~/.humancli/`:

| Arquivo | Permissão | Conteúdo |
|---|---|---|
| `~/.humancli/config.json` | `0600` | URL do servidor, API Key e session_id atual |
| `~/.humancli/session_id` | `0600` | ID da sessão ativa (plain text) |

O diretório `~/.humancli/` é criado com permissão `0700` (acesso restrito ao dono) na primeira execução de `init` ou `new`.

---

*HumanCLI — porque você não deveria precisar lembrar de comando nenhum.*