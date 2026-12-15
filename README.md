# Wallet

Microservicio servico para la gestión de cuentas (solo creación de cuentas) y transferencias de una billeteria digital

## Cómo ejecutar


```bash
cd backend
go run ./cmd/server          # escucha en :8080
go test -race ./...          # pruebas (el flag -race requiere CGO_ENABLED=1 y gcc en Windows)
```

Pantalla (con el backend corriendo en :8080):

```bash
cd frontend
npm install
npm run dev                  # abre la URL que muestra Vite; el proxy /api reenvía al backend
```

```bash
curl -X POST localhost:8080/accounts  -d '{"owner":"Ana","initial_balance":10000}'
curl -X POST localhost:8080/accounts  -d '{"owner":"Luis","initial_balance":0}'
curl -X POST localhost:8080/transfers -d '{"from_account_id":"acc_1","to_account_id":"acc_2","amount":2500}'
curl localhost:8080/accounts/acc_1
```

## Estructura

Arquitectura hexagonal: (adpater -> service -> domain)

 - domain: Entidades y reglas del negocio (Account, Transfer y los errores).
 - service: Casos de usos (crear cuenta, consultar por cuenta, transferir entre cuentas) y puertos (interfaces; AccountRepository y TransferRepository).
 - adapater: adapater/http convierte JSON en llamadas al servicio y los errores en códigos de estados HTTP. adapter/memory implementa los repositorios 
    con un mapa en memoria.

Cambiar la memoria por una base de datos implica agregar un adapater nuevo (adpater/postgres) que cumpla con las interfaces.
UpdatePair en una base de datos sería una transacción: abrir, bloquear las dos filas, ejecutar la función, guardar y confirmar.

## Decisión técnica más importante

Mutex para bloquear la ejecución de otras operaciones mientras termina todo el flujo de la operación en curso (buscar las cuentas, retirar, depositar y guardar).
Esto evita que solicitudes simultaneas vean fondos no actulizados. Usar solo un mutex evita quedarse atascado, el lock de una cuenta no se queda esperando el lock de otra cuenta.
Mutex se usa para caso practico de guardar en memoria y no en BD, cumplir el punto 4 de concurrencia (Ninguna cuenta puede quedar ensaldo negativo, no se puede perder ni crear dinero y el servicio no se puede bloquear. go
test -race debe pasar sin advertencia). Esto hace que las transferencias se realicen una detras de otra (en fila), no todas a la vez.

## Qué mejoraría con más tiempo

1. **Usar una base de datos con transacciones.** Ahora todo está en memoria y se pierde al reiniciar el servicio. Además, el registro de la transferencia se guarda después de mover los saldos, en un paso aparte. Con una base de datos haría las dos cosas en una sola transacción, para que o se haga todo o no se haga nada.

2. **Evitar transferencias duplicadas.** Si el cliente no recibe respuesta por un fallo de red y vuelve a intentarlo, la transferencia se haría dos veces. Pediría un identificador único por operación: si llega repetido, devuelvo el resultado anterior sin mover dinero otra vez.

3. **Bloquear solo las cuentas involucradas.** Hoy un solo mutex hace que todas las transferencias esperen en fila, aunque sean entre cuentas distintas. Bloquearía solo las dos cuentas de cada transferencia, siempre en el mismo orden (por ejemplo por ID) para que no se genere un deadlock. También agregaría pruebas del dominio y del HTTP para tener más seguridad.
