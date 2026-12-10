# Prueba Técnica con Go para PeriferiaIT Group

## Cómo ejecutar el servicio
*Requisito: Go 1.22, yo utilicé 1.26.12*
1. Clonar el repositorio:
    - git clone https://github.com/SofN3R/PruebaPeriferia.git
    - cd PruebaPeriferia
2. En la raíz de proyecto, abrir una terminal y ejecutar los siguientes comandos en orden:
    - go build ./...
    - go run .

3. para ejecutar las pruebas:
    - go test -race

4. Para probar los endpoints:
- Puedes utilizar postman si lo tienes o usar CURL en un terminal CMD:
    - Para crear cuentas:
        - curl.exe -i -X POST http://localhost:8080/accounts -H "Content-Type: application/json" --data-raw "{\"owner\":\"Ana\",\"initial_balance\":10000}"
        curl.exe -i -X POST http://localhost:8080/accounts -H "Content-Type: application/json" --data-raw "{\"owner\":\"Luis\",\"initial_balance\":500}"
    - Para consultar cuenta por id:
        - curl.exe -i http://localhost:8080/accounts/acc_1
    - Para realizar una transacción:
        - curl.exe -i -X POST http://localhost:8080/transfers -H "Content-Type: application/json" --data-raw "{\"from_account_id\":\"acc_1\",\"to_account_id\":\"acc_2\",\"amount\":2500}"


### Decisión técnica más importante que tomé:
La importante fue cómo manejar las transferencias concurrente entre cuentas *POST /transfers*
Decidí utilizar *Sync.mutex* con *s.mu.Lock()* que impide que otra operación consulte o modifique las cuentas hasta terminar esta transferencia. Esto impide que el dinero que se descuente sea exacto y no que hayan casos donde peticiones estén realizando una transferencia y que se descuente 2 veces el mismo dinero, lo que cumple con " no se puede perder ni crear dinero" indicado en la prueba. Mantener un solo bloqueo hace la lógica fácil de seguir; el costo es que las operaciones sobre las cuentas esperan brevemente su turno. Esto se podría mejorar a futuro evaluaruando los bloqueos por cuenta y así permitir más paralelismo en transacciones.
    - Después de esto, comprueba cuentas y fondos mientras mantiene este "bloqueo" mencionado. Si falta una cuenta, libera el mutex y responde 404. Si la cuenta origen no tiene suficiente saldo, lo libera y responde 422. 
    - Después realiza la resta del monto a la cuenta origen y lo suma a la cuenta destino. También crea el registro trf_1, con su respectiva fecha.

    *Ejemplo:*
    Si la cuenta origen tiene 10000 pesos, el destino 500 y se transfieren 2500, los saldos quedan en 7500 y 3000: el total sigue siendo 10500. Si dos transferencias intentan usar el mismo saldo a la vez, la segunda espera y luego comprueba el saldo ya actualizado.

- Cree también el archivo *transfers_test.go* que contiene los siguientes tests:
    - Transaccion exitosa.
    - Transacción no realizada porque la cuenta origen tiene fondos insuficientes
    - y un test que ejecuta 1000 transferencias concurrentes de 1 peso. Comprueba que todas respondan con 201, que queden registradas y que el total de los saldos no cambie.

### Herramientas utilizadas:
Go v 1.26.12
Visual Studio Code
Postman
Codex solo como apoyo.
Git y Github.
Terminal de windows.


