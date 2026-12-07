# Changelog

## 2026-12-06

- Autenticação por e-mail e senha com JWT e roles `user` e `reviewer`.
- Progressões salvas por usuário.
- Cadastro de formas de acorde para piano e violão, com fila de revisão.
- Cada acorde de uma progressão guarda a forma usada no violão e no piano.
- Limite de tentativas de login configurável.
- Schema `modula` no Postgres, com seed dos acordes e das formas de violão.
