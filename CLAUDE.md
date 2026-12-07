# modula-api

Convenção do projeto: sem comentários no código. O código deve ser autoexplicativo; nomes de função, tipo e variável carregam o significado. Todos os nomes e mensagens da API são em inglês.

## Autenticação

JWT (HS256) com validade de 30 dias, carregando só o ID do usuário. `RequireAuth` busca o usuário no banco a cada request, então a role vale na hora e uma conta excluída perde o acesso imediatamente.

Toda rota que lê ou escreve dado de usuário filtra pelo `user_id` do contexto, nunca por input do cliente. O upsert de progressões usa `ON CONFLICT ... WHERE user_id = ?`: um ID de outro usuário não é sobrescrito e a resposta é 409.

## Acordes

`internal/chords/enums.go` e `theory.go` espelham `lib/theory` do `modula-web` (qualidades, formato do ID, afinação, faixa do teclado). Mudou lá, mude aqui.
