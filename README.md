# humancli-client

> Interface de linha de comando para o humancli-server.
> Escreva comandos em linguagem natural e veja o agente agir em tempo real.

```bash
humancli "cria a pasta projeto e um README dentro"
```
```
  ✓ fs_mkdir
  ✓ fs_touch
    arquivo criado em projeto/README.md

Pasta 'projeto' criada com README.md.
```

---

## Instalação

### Linux

```bash
curl -fsSL https://raw.githubusercontent.com/weliton/humancli-client/main/installers/linux/install.sh | sh
```

Detecta a arquitetura automaticamente (amd64 / arm64), baixa o binário e instala em `/usr/local/bin`.

---

### macOS

Baixe o `.tar.gz` para o seu chip na [página de releases](https://github.com/weliton/humancli-client/releases):

- **Apple Silicon (M1/M2/M3):** `humancli-*-darwin-arm64.tar.gz`
- **Intel:** `humancli-*-darwin-amd64.tar.gz`

```bash
# exemplo para Apple Silicon
tar -xzf humancli-*-darwin-arm64.tar.gz
sudo mv usr/local/bin/humancli /usr/local/bin/humancli
humancli version
```

---

### Windows

1. Baixe `humancli-*-windows-amd64-installer.exe` na [página de releases](https://github.com/weliton/humancli-client/releases)
2. Execute o instalador
3. Abra um **novo** terminal (CMD ou PowerShell)
4. Digite `humancli init`

O instalador adiciona o `humancli` ao PATH automaticamente.

---

## Configuração

Na primeira vez, configure o cliente:

```bash
humancli init
```

```
Configurando humancli...

URL do servidor [http://localhost:8081]: http://meuservidor.com:8081
API Key: minha-chave-secreta

Configuração salva em ~/.humancli/config.json
Sessão iniciada: cli-a3f8b21c

Pronto! Use:
  humancli "cria a pasta projeto"
  humancli "lista os arquivos aqui"
```

---

## Uso

```bash
# comandos em linguagem natural
humancli "cria a pasta projeto"
humancli "lista os arquivos aqui"
humancli "cria um README dentro de projeto"
humancli "qual processo está usando a porta 3000?"
humancli "sobe o docker do projeto"

# nova conversa (agente esquece o contexto anterior)
humancli new

# outros
humancli version
humancli help
```

### Sessões e contexto

O agente lembra o contexto entre comandos enquanto a sessão for a mesma:

```bash
humancli "cria a pasta api"
#   ✓ fs_mkdir
# Pasta 'api' criada.

humancli "cria um main.go dentro dela"
#   ✓ fs_touch
# Arquivo 'api/main.go' criado.

humancli new
# Nova sessão iniciada: cli-d9e2f441
# O agente não lembrará mais da conversa anterior.
```

---

## Para desenvolvedores

### Build local

```bash
git clone https://github.com/weliton/humancli-client
cd humancli-client
make build        # gera ./humancli
make install      # instala via go install
make release      # compila para todos os sistemas em dist/
```

### Criar uma release

```bash
git tag v0.1.0
git push --tags
```

O GitHub Actions compila, empacota e publica automaticamente os instaladores para Linux, macOS e Windows.

---

## Estrutura do projeto

```
humancli-client/
├── cmd/humancli/            — entrypoint do CLI
├── internal/
│   ├── config/              — ~/.humancli/config.json
│   ├── session/             — gerenciamento de session_id
│   └── stream/              — cliente SSE para /v1/stream
├── installers/
│   ├── linux/install.sh     — script de instalação Linux
│   ├── macos/build_pkg.sh   — builder do .pkg macOS
│   └── windows/installer.nsi — script NSIS para Windows
├── .github/workflows/
│   └── release.yml          — pipeline de build e release
└── Makefile
```
