# Link Go

Encurtador de URLs em Go com net/http, PostgreSQL 16 e Redis 7.

## Executar

Instale Docker com Compose. Para executar os testes locais, instale também a versão de Go indicada em go.mod.

```bash
cp .env.example .env  # opcional
make dev
```

A API estará em http://localhost:8080. `make dev` constrói os contêineres e acompanha os logs da API. Use Ctrl+C para sair dos logs e `make down` para parar os serviços. O volume do PostgreSQL permanece disponível.

## Endpoints

| Método | Caminho | Descrição |
| --- | --- | --- |
| GET | /health | Processo HTTP ativo |
| GET | /ready | PostgreSQL disponível |
| GET | /metrics | Contagem e duração agregada das requisições |
| POST | /links | Criar link |
| GET | /links/{code} | Consultar dados do link |
| GET | /{code} | Redirecionar para a URL original |

```bash
curl -X POST http://localhost:8080/links \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com"}'
```

Use o código retornado nos exemplos abaixo.

```bash
curl http://localhost:8080/links/SEU_CODIGO
curl -i http://localhost:8080/SEU_CODIGO
```

## Configuração

O Compose lê o arquivo .env para substituição de variáveis. Consulte .env.example. A API recebe as variáveis pelo Compose. Para executar Go diretamente, exporte as variáveis no terminal e use os endereços locais de PostgreSQL e Redis.

## Migrations

Os arquivos SQL em migrations/ são incorporados ao binário. Na inicialização, a API aplica as versões pendentes em ordem de nome e registra as versões em schema_migrations. Adicione um novo arquivo numerado para cada mudança.

A primeira migration aceita uma tabela links existente da instalação manual anterior. Nesse caso, confirme que a tabela corresponde ao esquema da migration antes de iniciar a API.

## Testes

```bash
make test
go test -race ./...
make up
make integration
```

Os testes de integração usam PostgreSQL e Redis nas portas locais configuradas. Criam um link temporário e removem esse registro e sua chave de cache ao terminar. Use um banco de desenvolvimento ou de testes.

## Operação

O PostgreSQL é a fonte dos dados. O Redis armazena URLs consultadas por uma hora. Se o cache falhar, a API consulta o PostgreSQL. O servidor atende sinais SIGTERM e interrupção com encerramento gracioso.

O Dockerfile gera uma imagem de execução mínima. O CI executa testes unitários, de integração e o build da imagem. Para publicar, configure o ambiente de destino, as variáveis e o armazenamento persistente do PostgreSQL. O deploy depende da infraestrutura escolhida.
