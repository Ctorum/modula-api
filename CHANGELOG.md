# Changelog

## 2026-12-08

- Limite de 200 progressões por usuário: criar além disso devolve 422, e `GET /progressions` não corta mais progressões em silêncio.
- `Retry-After` exposto via CORS para o app mostrar quanto esperar após 429.

## 2026-12-07

- Favoritos de formas de acorde e progressões, organizados em pastas.
- Nome do usuário (`PATCH /auth/me`) e troca de senha (`PUT /auth/password`), que invalida as outras sessões.
- Progressões podem ser públicas; `GET /progressions/public` lista as de outras pessoas com o nome do autor.

## 2026-12-06

- Autenticação por e-mail e senha com JWT e roles `user` e `reviewer`.
- Progressões salvas por usuário.
- Cadastro de formas de acorde para piano e violão, com fila de revisão.
- Cada acorde de uma progressão guarda a forma usada no violão e no piano.
- Limite de tentativas de login configurável.
- Schema `modula` no Postgres, com seed dos acordes e das formas de violão.
