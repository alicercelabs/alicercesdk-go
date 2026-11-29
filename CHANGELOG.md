# Changelog

Versões seguem [semver](https://semver.org/lang/pt-BR/). Enquanto for 0.x, versão menor pode quebrar compatibilidade, e quando quebrar fica escrito aqui. A tag de cada versão é `vX.Y.Z`, que é o que o `go get` resolve.

## Não lançado

- `CNPJ.Get` aceita CNPJ alfanumérico (IN RFB 2.229/2024). Só `.`, `/`, `-` e espaço saem antes da chamada, as letras vão pra API validar.
- `Holiday.Categoria` (`feriado`, `ponto_facultativo` ou `data_comemorativa`), e a doc de `Feriados.List` diz que cada feriado só aparece a partir do ano da lei.
- `DiasUteisOptions.ContarFacultativosComoUteis` conta Carnaval e Corpus Christi como dia útil (`facultativos=false`).
- `RegistroBRResult.Motivos` explica por que um domínio livre não pode ser registrado. A doc avisa que só `.br` é aceito.

## 0.2.0

Quebra compatibilidade:

- `Cron.Create`/`Cron.Update`: o job roda uma função WASM publicada pela mesma conta (`image_type` sempre `"function"`, `image_source` é o nome da função). Job com imagem Docker a API não aceita mais.
- `go 1.22` no `go.mod`, no lugar de `go 1.25.0`. Não quebra quem usa, mas muda o mínimo declarado.

Novo:

- APIs: CNPJ, CPF, Feriados, Dias Úteis, ISBN, IBGE, Bancos, NCM, OMS, Câmbio, Taxas, Registro BR e PIX. `QRCode.Pix`, `IP.Batch`, `IP.SelfIP`, `NCM.List` e `OMS.List`.
- `IsQuotaExceeded` (413, cota de armazenamento do KV e da Queue), `IsForbidden` (403) e `IsServiceUnavailable` (503). `APIError.RetryAfter` preenchido também no 503.
- Retry com backoff e jitter só em método idempotente, erro de conexão tipado, `User-Agent` com a versão do SDK.
- `EdgeDBQueryResult.Truncated`.
- `Cron.ListPage` e `UpTime.ListPage` pra pegar uma página só, e `UpTime.ChecksN` com `limit`. `List` percorre todas as páginas.
- `ContarFeriadosComoUteis` no lugar de `ExcluirFeriados`, que segue funcionando, marcado como deprecated.

Corrigido:

- Parâmetro de path vai escapado: chave de KV com `?`, `#`, `/` ou `%` deixa de cair em outra URL.
- `Login`/`Register` trocam o token sob trava, então o `*Client` pode ser compartilhado entre goroutines.
- Corpo de resposta lido com limite, e o `String()` do client mostra só o começo da chave.
- Campos `risk`, `anycast`, `carrier` e `company` saíram do resultado de IP: nunca tiveram fonte de dado.

## 0.1.0

Primeira versão: as 16 APIs de produto da época, auth e conta (API keys, uso).
