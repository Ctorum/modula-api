# Modula API

API do Modula (Go, gin, gorm, Postgres): autenticação, progressões salvas e cadastro com revisão de formas de acorde para piano e violão. Os IDs são TypeIDs (`usr_`, `voic_`, `prog_`); o ID de um acorde é o mesmo do front (`0:maj`, `0:dom7/7`).

## Rodar

```sh
cp .env.example .env
go tool air
go test ./...
```

No `.env`, ajuste `DATABASE_DSN` e gere `JWT_SECRET` com `openssl rand -hex 32`.

As tabelas são criadas na inicialização (AutoMigrate), no schema `modula`. O boot também insere os 2.592 acordes e as formas de violão do [chords-db](https://github.com/tabsy-gr/chords-db) (MIT, licença em `internal/chords/LICENSE-chords-db.txt`), já aprovadas.

## Revisores

Cadastre a conta, coloque o e-mail em `REVIEWER_EMAILS` (separados por vírgula) e reinicie a API. A promoção só vale para contas que já existem, para ninguém ganhar a role registrando antes um e-mail da lista. Para remover a role, tire o e-mail da lista e atualize `modula.users.role` no banco.

## Limite de login

| Variável | Padrão | O que limita |
|---|---|---|
| `LOGIN_MAX_ATTEMPTS` | 5 | Tentativas erradas por IP e e-mail |
| `LOGIN_MAX_ATTEMPTS_PER_IP` | 20 | Tentativas erradas por IP, somando todos os e-mails |
| `LOGIN_WINDOW_MINUTES` | 15 | Duração da janela |

Ao estourar o limite, a resposta é 429 com `Retry-After` (em segundos, exposto via CORS para o navegador ler). Um login certo zera a contagem daquele e-mail. A contagem fica em memória: reiniciar a API zera, e cada instância conta a sua.

Atrás de um proxy reverso, coloque o IP ou a rede dele em `TRUSTED_PROXIES`. Sem isso, todos os clientes aparecem com o IP do proxy e dividem o mesmo limite.

## Endpoints

| Método e caminho | Acesso | O que faz |
|---|---|---|
| `GET /health` | público | Situação do serviço |
| `POST /auth/register`, `POST /auth/login` | público | `{email, password}`; devolve `{token, user}` |
| `GET /auth/me` | logado | Usuário atual com a role |
| `PATCH /auth/me` | logado | `{name}` (até 60 caracteres) |
| `PUT /auth/password` | logado | `{current_password, new_password}`; devolve um token novo e invalida os anteriores |
| `GET /progressions` | logado | Progressões do usuário, até 200 |
| `GET /progressions/public` | logado | públicas de outras pessoas, `offset`, 20 por página; `{items, total}` com `author` (nome, nunca o e-mail) |
| `POST /progressions` | logado | Cria (`name`, `chords`, `forms`, `key`, `capo`, `public`; privada por padrão, e sem o campo a visibilidade não muda) |
| `PUT /progressions/:id` | logado | Cria ou substitui; usado para desfazer exclusão. Criar a 201ª devolve 422 |
| `DELETE /progressions/:id` | logado | Exclui |
| `GET /library` | logado | `{folders, favorites}` do usuário; progressão alheia que virou privada vem sem `progression` |
| `POST /folders` | logado | `{name}` (até 60), único por usuário |
| `PATCH /folders/:id` | logado | `{name}` |
| `DELETE /folders/:id` | logado | exclui a pasta; os favoritos ficam sem pasta |
| `POST /favorites` | logado | `{kind: "chord", chord_id, instrument, positions, capo, folder_id?}` ou `{kind: "progression", progression_id, folder_id?}`; repetir devolve o existente |
| `PATCH /favorites/:id` | logado | `{folder_id}`; vazio tira da pasta |
| `DELETE /favorites/:id` | logado | remove dos favoritos |
| `GET /voicings` | público | Formas aprovadas |
| `POST /voicings` | logado | `{chord_id, instrument, positions, name}`; entra como pendente |
| `GET /voicings/mine` | logado | Envios do usuário e o resultado da revisão |
| `DELETE /voicings/:id` | logado | Exclui um envio próprio ainda não aprovado |
| `GET /review/voicings` | revisor | `status`, `instrument`, `limit`, `offset` |
| `PATCH /review/voicings/:id` | revisor | `{status: "approved" \| "rejected" \| "pending", note?}`; `pending` devolve à fila e limpa o revisor; sem `note`, a nota atual é mantida |

`positions` no violão são as 6 cordas, da grave à aguda (`null` = muda, `0` = solta). No piano são números MIDI de 48 a 71, em ordem crescente.

`forms` é opcional e tem um item por acorde: `{guitar?, piano?}` ou `null`, no mesmo formato de `positions`. As casas do violão contam a partir do `capo` da progressão.

Todas as respostas usam o envelope `{success, message, data?, detail?}`.
