# Prompt original

> Cria do zero uma API de encurtador de URL em Go usando o Echo v4
> (github.com/labstack/echo/v4) e SQLite como banco, num módulo novo com uma
> estrutura simples tipo cmd/server/main.go e o resto em internal/, separando
> handler, serviço e repositório. A ideia é ter um POST /api/links que recebe
> um JSON com a URL original (e, se quiser, um alias customizado) e devolve o
> código curto e a URL encurtada completa. Também quero um GET /:code que
> redireciona pra URL original com 302 e soma um no contador de cliques, e um
> GET /api/links/:code que devolve os dados do link com a contagem de
> cliques e a data de criação. Valida a URL de entrada aceitando só http e
> https. Retorna 400 com uma mensagem clara quando ela vier inválida ou o
> JSON vier malformado, 404 quando o código não existir, 409 quando o alias
> customizado já estiver em uso e 500 com mensagem genérica quando der erro
> inesperado no banco. Gera os códigos em base62 com uns 7 caracteres usando
> crypto/rand e trata colisão. Pro SQLite, usa o modernc.org/sqlite, que é
> Go puro e dispensa CGO, com database/sql. Cria a tabela no startup com uma
> migração simples e idempotente, com índice UNIQUE no código, e deixa o
> banco garantir a unicidade em vez de checar antes e inserir depois. Faz o
> incremento de cliques com um UPDATE atômico (clicks = clicks + 1), liga WAL
> e busy_timeout pra aguentar acesso concorrente e usa queries parametrizadas
> em tudo. Deixa o repositório atrás de uma interface pra os handlers e o
> serviço não dependerem do banco direto. Configura a porta, a base URL e o
> caminho do arquivo do banco por variável de ambiente com default razoável,
> usa os middlewares Logger e Recover do Echo e faz graceful shutdown
> ouvindo SIGINT e SIGTERM, fechando a conexão com o banco direito. Antes de
> escrever o código, dá uma olhada na documentação atual do Echo v4 e do
> driver do SQLite pra não usar API velha ou depreciada. Os testes são parte
> da entrega tanto quanto o código, então trata eles com o mesmo cuidado. Usa
> testify (require pra pré-condição, assert pro resto), subtests com t.Run de
> nome descritivo, o padrão arrange-act-assert e table-driven onde fizer
> sentido. Cobre o gerador de código (tamanho, só caracteres base62 e nenhuma
> repetição em alguns milhares de gerações) e a validação de URL com casos
> válidos e inválidos: vazio, sem esquema, sem host, ftp, javascript: e URL
> gigante. No serviço, usa um fake do repositório pra simular colisão nas
> primeiras tentativas, alias duplicado e erro do banco. Testa o repositório
> contra um SQLite de verdade num arquivo em t.TempDir(): criar, buscar,
> incrementar, violação do UNIQUE, a migração rodando duas vezes sem
> quebrar e várias goroutines incrementando o mesmo link ao mesmo tempo, com o
> total batendo exato. Testa os handlers via httptest, conferindo status,
> corpo JSON e header Location em todos os caminhos de sucesso e de erro. Por
> último, faz um teste de integração ponta a ponta que sobe a app inteira com
> httptest.NewServer e um SQLite temporário e percorre o fluxo criar,
> redirecionar e consultar estatísticas, usando um http.Client que não segue
> redirect. Mira pelo menos 80% de cobertura nos pacotes de internal/, deixa
> um Makefile com alvos test e cover e faz também um README curto mostrando
> como rodar a app e os testes, com exemplos de curl. Capricha nisso, gasta
> quantos tokens precisar e itera até o código ficar limpo e idiomático e os
> testes passarem de verdade, sem atalhos tipo t.Skip, teste que não afirma
> nada, mockar o banco onde dava pra testar de verdade ou deixar TODO no lugar
> de funcionalidade. No final, roda go build, go vet, golangci-lint (se
> estiver instalado) e go test -race -coverprofile=coverage.out ./... seguido
> de go tool cover -func=coverage.out, e me mostra a saída com a cobertura
> total. Pra provar que os testes pegam bug de verdade, quebra de propósito a
> validação de URL e o incremento de cliques, um de cada vez, confirma que
> algum teste falha e desfaz. Depois sobe o servidor de verdade e testa com
> curl: cria um link, segue o redirect com curl -i conferindo o status e o
> header Location e consulta as estatísticas pra ver o contador subir. Confere
> também que URL inválida dá 400, código inexistente dá 404 e alias repetido
> dá 409. Aí derruba o servidor, sobe de novo e confirma que o link e o
> contador continuam lá. E me fala claramente o que você não conseguiu rodar
> ou verificar.
