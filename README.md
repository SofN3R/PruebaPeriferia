# Prueba Técnica con Go para PeriferiaIT Group

## Inicio de prueba
Hora de inicio de la prueba: 1:00 pm
Comencé por instalar una versión de Go reciente y estable, seleccioné la versión 1.26.12
Cree el folder para comenzar a trabajar e inicialicé el proyecto con *go mod init wallet*, iniciando así
el módulo llamado Wallet.
Posteriormente inicié *git init* y comencé con la redacción del README. Subí los cambios a git como base inicial.

## Siguientes pasos
- Crear el archivo main.go, donde configuré la escucha del puerto 8080.
- Se crean 2 nuevos archivos, *models.go* donde guardamos los type correspondientes a accounts y el request para crear una cuenta. A demás, *store.go* que nos permitirá manejar la data en memoria.

### Crear el primer método *POST /accounts*
- Luego cree el archivo *accounts.go* para crear el handler que va a contener la lógica para crear una cuenta.

Me detuve en la creación de los endpoints para poder instalar GCC para poder correr el comando *go test -race*

- Se corrió go test -race, dió OK y se generó el archivo *accounts_test.go*, también hice pruebas manuales en postman haciendo la petición POST para crear una cuenta y revisé las validaciones:
 - 400: JSON mal formado, owner vacío y balance en valor negativo

### Paso ahora al método *GET /accounts/{id}*:
- Añadí la ruta al main.go y 