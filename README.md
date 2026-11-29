# alicercesdk-go

[![CI](https://github.com/alicercelabs/alicercesdk-go/actions/workflows/ci.yml/badge.svg)](https://github.com/alicercelabs/alicercesdk-go/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/alicercelabs/alicercesdk-go/main/.github/badges/coverage.json)](https://github.com/alicercelabs/alicercesdk-go/actions/workflows/ci.yml)

SDK oficial em Go para a [AlicerceLabs](https://alicercelabs.com.br): IP, CEP, DNS, email, filas, banco de dados edge, execução de WASM e o resto das 29 APIs, todas atrás do mesmo formato de resposta. As de consulta pura (IP, CEP, DNS, email, SSL, confiabilidade, mapas, QR code, imagem, fatura) respondem sem nenhuma credencial: `New("")` já funciona, numa cota menor. Pra cota maior nessas, ou pra usar as que guardam dado seu (chave-valor, fila, banco edge, funções, cron, uptime, que sempre exigem credencial), você precisa de uma API key, ver "Ainda não tem uma chave?" abaixo.

Zero dependências externas, só a standard library. Precisa de Go 1.22 ou mais novo.

```bash
go get github.com/alicercelabs/alicercesdk-go
```

## Início rápido

```go
package main

import (
	"context"
	"fmt"

	alicercelabs "github.com/alicercelabs/alicercesdk-go"
)

func main() {
	client := alicercelabs.New("alk_...")

	endereco, err := client.CEP.Get(context.Background(), "01310100", nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(endereco.Logradouro) // "Avenida Paulista"
}
```

Ainda não tem uma chave? Crie a conta e gere uma API key no painel, em [app.alicercelabs.com.br](https://app.alicercelabs.com.br). A chave não expira e é o jeito recomendado de autenticar. Nas APIs de consulta pura, `New("")` funciona sem nada disso, numa cota menor por IP (100/dia em vez de 1.000/dia).

Dá pra fazer o cadastro pelo próprio SDK também. `Register`/`Login` guardam o token no client sozinhos, só que esse token é um JWT de sessão e expira. Use isso pra script descartável ou pra criar a API key de verdade logo em seguida:

```go
client := alicercelabs.New("")
_, err := client.Auth.Register(ctx, "voce", "voce@exemplo.com", "alguma-coisa-forte")
nova, err := client.Account.APIKeys.Create(ctx, "meu-servico")
fmt.Println(nova.Key) // guarde e use no New() daqui pra frente
```

## O que tem aqui

Um campo por API, todos no mesmo client:

| Campo | API |
|---|---|
| `client.IP` | IP Intelligence: geo, ASN, cloud, VPN/Tor (`Lookup`/`Self`/`SelfIP`/`Batch`) |
| `client.CEP` | Endereço a partir do CEP |
| `client.CNPJ` | Consulta de CNPJ (fonte local + fallback BrasilAPI) |
| `client.CPF` | Validação de CPF e região fiscal |
| `client.Feriados` | Feriados nacionais por ano |
| `client.DiasUteis` | Contagem de dias úteis num intervalo |
| `client.ISBN` | Metadados de livro por ISBN |
| `client.IBGE` | Regiões, estados, municípios e classes CNAE |
| `client.Bancos` | Lista de bancos (participantes do STR) |
| `client.NCM` | Nomenclatura Comum do Mercosul (`Get` por código, `List` com a tabela inteira) |
| `client.OMS` | CID-10 (`CID10` por código, `List` com todos) |
| `client.Cambio` | Cotação de câmbio (PTAX) |
| `client.Taxas` | Taxas e índices oficiais (Selic, CDI, IPCA, IGP-M) |
| `client.RegistroBR` | Disponibilidade de domínio .br |
| `client.PIX` | Participantes do PIX |
| `client.DNS` | Consulta DNS |
| `client.Email` | Verificação de email |
| `client.SSL` | Checagem de certificado |
| `client.Maps` | Geocodificação e rotas. O `Reverse` é o equivalente do Geolocation da BrasilAPI |
| `client.Trust` | Score de confiabilidade |
| `client.KV` | Armazenamento chave-valor |
| `client.Queue` | Filas FIFO |
| `client.EdgeDB` | Banco de dados edge (SQLite por cliente) |
| `client.Cron` | Jobs agendados que rodam uma função sua (WASM) |
| `client.UpTime` | Monitoramento de uptime |
| `client.QRCode` | Gerador de QR Code |
| `client.Imagem` | Transformação de imagem |
| `client.Templating` | Geração de fatura em PDF |
| `client.Functions` | Execução de WASM |
| `client.Auth` | Registro, login, perfil |
| `client.Account` | Suas próprias API keys e analytics de uso |

Cada parâmetro e cada campo de resposta está documentado em [alicercelabs.com.br](https://alicercelabs.com.br).

## Exemplos

**Ver seus próprios dados de conta e uso:**

```go
me, _ := client.Auth.Me(ctx)
fmt.Println(me.Username, me.Email)

uso, _ := client.Account.Usage(ctx, 7) // últimos 7 dias
for _, linha := range uso {
	fmt.Println(linha.API, linha.Operation, linha.RequestCount)
}
```

**Gerenciar API keys:**

```go
nova, _ := client.Account.APIKeys.Create(ctx, "ci-pipeline")
fmt.Println(nova.Key) // só aparece aqui, salve agora

keys, _ := client.Account.APIKeys.List(ctx)
for _, k := range keys {
	fmt.Println(k.Name, k.Active)
}
```

**KV, Queue, Edge DB:**

```go
client.KV.Put(ctx, "tema", "escuro", 3600)
valor, _ := client.KV.Get(ctx, "tema") // "escuro"

client.Queue.Push(ctx, "pedidos", "pedido-123")
msg, ok, _ := client.Queue.Pull(ctx, "pedidos", 3) // long-poll de até 3s

client.EdgeDB.Query(ctx, "meubanco", "CREATE TABLE t (id INTEGER PRIMARY KEY, nome TEXT)", nil)
client.EdgeDB.Query(ctx, "meubanco", "INSERT INTO t (nome) VALUES (?)", []any{"Fulano"})
resultado, _ := client.EdgeDB.Query(ctx, "meubanco", "SELECT * FROM t", nil)
fmt.Println(resultado.Rows)
if resultado.Truncated {
	// passou de 1000 linhas ou 4 MB: pagine com LIMIT/OFFSET
}
```

KV tem cota de 32 MB por conta (chave + valor somados) e Queue de 64 MB somando todas as filas, com no máximo 100 filas. Passou disso, a escrita volta 413 e `IsQuotaExceeded(err)` dá `true`. A chave `__keys__` é reservada no KV. No EdgeDB o sandbox recusa com 400 `ATTACH`, `VACUUM`, tabela `TEMP`, `load_extension` e quase todo `PRAGMA` (só passam os de leitura de schema, tipo `table_info` e `index_list`).

**Endpoints que devolvem arquivo** (QRCode, Imagem, Templating, Functions `Invoke`) devolvem um `*BinaryResponse`, não o envelope JSON de sempre:

```go
qr, _ := client.QRCode.Generate(ctx, "https://alicercelabs.com.br", 512)
qr.Save("qrcode.png")

pix, _ := client.QRCode.Pix(ctx, alicercelabs.PixParams{
	Chave:  "11999999999",
	Nome:   "Fulano de Tal",
	Cidade: "Sao Paulo",
	Valor:  10.50, // opcional, sem isso quem paga digita o valor
})
pix.Save("pix.png")
fmt.Println(pix.CopiaCola) // o mesmo payload em texto, pra quem quiser mostrar o "copia e cola"

fatura, _ := client.Templating.Invoice(ctx, alicercelabs.InvoiceRequest{
	Issuer:    alicercelabs.InvoiceParty{Name: "Minha Empresa"},
	Recipient: alicercelabs.InvoiceParty{Name: "Cliente Exemplo"},
	Items: []alicercelabs.InvoiceItem{
		{Description: "Consultoria", Quantity: 2, UnitPrice: 500},
	},
})
fatura.Save("fatura.pdf")
```

**Functions** (WASM, qualquer linguagem que compile pra WASI, incluindo o próprio Go):

```go
wasm, _ := os.ReadFile("minha_funcao.wasm")
client.Functions.Deploy(ctx, "minha", wasm)

resposta, _ := client.Functions.Invoke(ctx, "minha", []byte("algum corpo"))
fmt.Println(string(resposta.Content))
```

A função tem até 1 MB de stdout. Passou disso a execução é abortada e o `Invoke` volta 500. Imagem acima de 40 megapixels (largura x altura) volta 400 no `Imagem.Transform` e no `Analyze`, antes de decodificar qualquer pixel.

**Cron** roda uma função que você já publicou com `Functions.Deploy`. Job com contêiner Docker não existe mais: `image_type` é sempre `"function"` (o padrão, se omitir) e `image_source` é o nome da função. `"image"` e `"git"` voltam 400.

```go
wasm, _ := os.ReadFile("relatorio.wasm") // GOOS=wasip1 GOARCH=wasm go build -o relatorio.wasm .
client.Functions.Deploy(ctx, "relatorio-diario", wasm)

job, err := client.Cron.Create(ctx, alicercelabs.CronJob{
	"name":         "relatório diário",
	"schedule":     "0 9 * * 1-5",
	"image_type":   alicercelabs.CronImageTypeFunction,
	"image_source": "relatorio-diario",
	"command":      "--formato csv",             // vira os.Args[1:]
	"env_vars":     map[string]string{"TOKEN": "..."},
	"memory_limit": "64m",                       // padrão 64m, teto 256m
	"timeout_sec":  120,                         // padrão 60, teto 900
})
```

Cada conta tem no máximo 20 jobs ativos. `cpu_limit` ainda é aceito, mas é ignorado. A função recebe `{"job_id","job_name","scheduled_at"}` no stdin, sucesso é exit code 0 e não tem filesystem. HTTP(S) de saída sai pela função de host `alicerce.http_request` (só IP público, portas 80 e 443). A ABI e um exemplo completo em Go estão em [alicercelabs.com.br/apis/cron](https://alicercelabs.com.br/apis/cron).

`Cron.List` e `UpTime.List` seguem a paginação da API até o fim e devolvem tudo. Pra controlar a página na mão, use `ListPage(ctx, limit, offset)` (limit até 200). `UpTime.Checks` traz as 50 checagens mais recentes e `UpTime.ChecksN(ctx, id, n)` até 200.

## Erros

Toda resposta de erro da API vira um `*alicercelabs.APIError`:

```go
endereco, err := client.CEP.Get(ctx, "00000000", nil)
if err != nil {
	var apiErr *alicercelabs.APIError
	if errors.As(err, &apiErr) {
		fmt.Printf("erro %d: %s\n", apiErr.StatusCode, apiErr.Message)
	}
}
```

Ou use os helpers de conveniência pra checar o status sem desempacotar o erro você mesmo:

```go
if alicercelabs.IsNotFound(err) { ... }
if alicercelabs.IsRateLimit(err) {
	var apiErr *alicercelabs.APIError
	errors.As(err, &apiErr)
	fmt.Println("espera", apiErr.RetryAfter, "segundos")
}
```

| Helper | Status |
|---|---|
| `IsValidationError` | 400 |
| `IsAuthenticationError` | 401 |
| `IsForbidden` | 403 (por exemplo `Cron.WorkerStart`/`WorkerStop` sem ser admin) |
| `IsNotFound` | 404 |
| `IsQuotaExceeded` | 413 (cota de armazenamento do KV ou da Queue, ou limite de filas) |
| `IsRateLimit` | 429 (`APIError.RetryAfter`, em segundos) |
| `IsServiceUnavailable` | 503 (`APIError.RetryAfter` vem preenchido quando a API mandou `Retry-After`) |

Quando a requisição nem chega a ter resposta HTTP (DNS, conexão recusada, TLS, timeout), o erro é um `*alicercelabs.ConnectionError`, com o erro original em `Err` e `Timeout()` pra saber se foi estouro de tempo.

O SDK repete sozinho as requisições idempotentes (GET, PUT, DELETE), até 2 tentativas a mais. 502, 504 e falha de conexão (menos timeout) são repetidos com backoff exponencial e jitter. 429 e 503 só são repetidos quando vêm com `Retry-After` de até 5 segundos, esperando esse tempo. Sem o header, o 503 da API costuma ser coisa que retry não resolve (endereço que o geocodificador não achou, banco não configurado) e cada tentativa gastaria cota. POST nunca é repetido (`Queue.Push`, `Cron.Create`, `Cron.Trigger`, `Functions.Invoke` etc.).

Com `Retry-After` maior que 5 segundos o SDK não espera: devolve o erro na hora com `RetryAfter` preenchido e você decide. É o caso da janela horária do 429 e do 503 com `Retry-After: 30` que as rotas caras (Imagem, Functions, EdgeDB, Cron, Email, Templating, Maps e `CEP.Distance`) devolvem quando o Redis da API está fora.

## Configuração avançada

```go
client := alicercelabs.New(
	"alk_...",
	alicercelabs.WithAPIBase("https://api.alicercelabs.com.br"),      // padrão
	alicercelabs.WithAccountBase("https://app.alicercelabs.com.br"),  // padrão, só client.Account.*
	alicercelabs.WithTimeout(30*time.Second),
	alicercelabs.WithMaxRetries(2),             // 0 desliga o retry
	alicercelabs.WithMaxRetryWait(5*time.Second),
	alicercelabs.WithUserAgent("minha-app/1.2"), // vai no fim do User-Agent
)
```

Toda requisição sai com `User-Agent: alicercelabs-go/<versão> (<versão do Go>; <os>/<arch>)`. Imprimir o client (`fmt.Println(client)`, `%+v`) mostra só o começo da chave. O mesmo `*Client` pode ser usado em várias goroutines. Só troque `client.APIKey` na mão antes de compartilhar ele, `Login`/`Register` atualizam o token com trava.

`AccountBase` existe separado de `APIBase` porque API keys e analytics de uso vivem no backend do painel, não no host das APIs de produto. Não precisa pensar nisso no dia a dia, o SDK já manda cada chamada pro host certo.

## Versões e compatibilidade

| | |
|---|---|
| SDK | 0.2.0, o que mudou em cada versão está no [CHANGELOG](CHANGELOG.md) |
| Go | 1.22 ou mais novo (o CI roda 1.22, 1.23, 1.24 e 1.25) |
| API | `/api/v1` |

Enquanto o SDK estiver em 0.x, versão menor pode quebrar compatibilidade, e o que quebra fica escrito no CHANGELOG. Cada versão é uma tag `vX.Y.Z`; pra fixar uma, `go get github.com/alicercelabs/alicercesdk-go@vX.Y.Z`.

## Desenvolvimento

```bash
go build ./...
go vet ./...
go test ./...              # unitários, ~90% de cobertura de statements
go test -cover ./...       # com o número de cobertura
```

Os testes unitários sobem um `httptest.Server` real e batem nele, um teste por método de API (`resources_test.go`), mais a máquina de request/erro em si (`client_test.go`) e as ramificações de erro (`errorpaths_test.go`, `coverage_test.go`).

### Testes de integração

`integration_test.go` bate numa instância real da AlicerceLabs (produção por padrão), usando a mesma API pública que qualquer chamador usaria. Ele registra uma conta descartável de verdade, cria e apaga recursos de verdade (chaves KV, uma fila, um Edge DB, uma função, um job de cron apontando pra outra função publicada no próprio teste, um monitor de uptime, uma API key) e no fim apaga a própria conta. As funções são compiladas na hora com `GOOS=wasip1 GOARCH=wasm`, então precisa do `go` no PATH. Por isso é opt-in, atrás de uma build tag:

```bash
ALICERCELABS_INTEGRATION=1 go test -tags integration -run TestIntegration -v .
```

`ALICERCELABS_API_BASE`/`ALICERCELABS_ACCOUNT_BASE` apontam pra uma instância self-hosted em vez de produção, se for o caso.

Não testado de propósito: `Cron.WorkerStart`/`WorkerStop` e `UpTime.WorkerStart`/`WorkerStop`. Esses controlam um daemon compartilhado por toda a instância, não algo isolado à conta de teste, então pará-lo aqui afetaria usuários de verdade. `WorkerStatus` (só leitura) é testado no lugar deles.

## Licença

MIT
