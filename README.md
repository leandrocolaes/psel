# Obsidian Web

![Screenshot_20260220_162927.png](img/Screenshot_20260220_162927.png)

O projeto visa estruturar o básico de um backend Go usando proxy para o PSEl do PATOS tentei implementar um gerenciador e editor de md utilizando como exemplo o Obsidian.

## Projeto
A parte do gerenciamento central de request é lidado com o proxy que separa para os dois server, backend e post, depedendo do método do request.

GET requests do client(navegador) são enviados do proxy ao backend que enviará corretamente para o proxy e posteriormente para o client.

POST requests são enviados para o post server que irá manipular os arquivos md para serem utilizados pelo backend

## Trajetória
Iniciei o projeto sem conhecimento prévio em Golang e Network durante as férias de final de ano com o livro Network Programming with Go. 

## To do
 - [x] r0: cria um file, mas sem poder edita-lo;
 - [ ] r1: cria um file, edita e salva;
 - [ ] r2: ver demais files criados;
 - [ ] r3: ver, editar, salvar files criados;
 - [ ] r4: informar, detalhar, possíveis erros;
 - [ ] r5: fazer testes com o pacote testing.

## Referências
- Network Programming with Go: Code Secure and Reliable Network Services from Scratch
    - Ensina o básico de network;
    - Informa os códigos explicando brevemente algumas partes;
    - O básico de Go é um requisito;
- Gemini
    - Dúvidas sobre as funções do livro;
    - Gemini para pegar o script.js, usando o content Type;
    - Como escrever corretamente o .md no html;
    - Básico de html e javascript;
    - Como mudar de página e mandar request por javascript;

