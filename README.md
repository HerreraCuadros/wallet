# Wallet

Microservicio servico para la gestión de cuentas (solo creación de cuentas) y transferencias de una billeteria digital

## Cómo ejecutar

El proyecto tiene dos partes: `backend/` (Go) y `frontend/` (React + TypeScript + Vite). Para usarlo completo hay que levantar las dos, cada una en su propia terminal. Requisitos: Go 1.22+ y Node 20.19+.

Terminal 1, backend:

```bash
cd backend
go run ./cmd/server          # escucha en :8080
```

Terminal 2, frontend (con el backend ya corriendo):

```bash
cd frontend
npm install
npm run dev                  # abre la URL que muestra Vite (normalmente http://localhost:5173)
```

## Cómo probar

```bash
cd backend
go test -race ./...          # el flag -race requiere CGO_ENABLED=1 y gcc en Windows
```

El frontend no tiene pruebas automáticas (el enunciado no las pide); se valida con `npm run build` y `npm run lint`.

También se puede probar la API directamente:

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

### Frontend

Una sola pantalla con tres secciones (crear cuenta, consultar cuenta y transferir).

 - src/api: tipos del contrato y el cliente `fetch`, que convierte las respuestas de error en un `ApiError` con el mensaje de la API.
 - src/hooks: `useApiAction`, un hook que maneja el estado de cargando, resultado y error de una llamada. Lo usan las tres secciones.
 - src/components: las tres secciones y piezas compartidas (`Field`, `SubmitButton`, `ResultView`).

El navegador llama a `/api/...` y el proxy de Vite (vite.config.ts) lo reenvía al backend en :8080, por eso no hace falta habilitar CORS.
El botón se deshabilita mientras la solicitud está en curso y los errores (400, 404, 422) se muestran con el mensaje que devuelve la API.
Cuando la operación sale bien, el formulario se limpia y el resultado se rotula con lo que fue (Última cuenta creada, Última consulta o Última transferencia); si falla, los campos se conservan para poder corregirlos.

## Decisión técnica más importante

Mutex para bloquear la ejecución de otras operaciones mientras termina todo el flujo de la operación en curso (buscar las cuentas, retirar, depositar y guardar).
Esto evita que solicitudes simultaneas vean fondos no actulizados. Usar solo un mutex evita quedarse atascado, el lock de una cuenta no se queda esperando el lock de otra cuenta.
Mutex se usa para caso practico de guardar en memoria y no en BD, cumplir el punto 4 de concurrencia (Ninguna cuenta puede quedar ensaldo negativo, no se puede perder ni crear dinero y el servicio no se puede bloquear. go
test -race debe pasar sin advertencia). Esto hace que las transferencias se realicen una detras de otra (en fila), no todas a la vez.

## Qué mejoraría con más tiempo

1. **Usar una base de datos con transacciones.** Ahora todo está en memoria y se pierde al reiniciar el servicio. Además, el registro de la transferencia se guarda después de mover los saldos, en un paso aparte. Con una base de datos haría las dos cosas en una sola transacción, para que o se haga todo o no se haga nada.

2. **Evitar transferencias duplicadas.** Si el cliente no recibe respuesta por un fallo de red y vuelve a intentarlo, la transferencia se haría dos veces. Pediría un identificador único por operación: si llega repetido, devuelvo el resultado anterior sin mover dinero otra vez.

3. **Bloquear solo las cuentas involucradas.** Hoy un solo mutex hace que todas las transferencias esperen en fila, aunque sean entre cuentas distintas. Bloquearía solo las dos cuentas de cada transferencia, siempre en el mismo orden (por ejemplo por ID) para que no se genere un deadlock. También agregaría pruebas del dominio y del HTTP para tener más seguridad.

4. **Usar TanStack Query en el frontend.** Hoy cada sección maneja a mano el estado de cargando y error con mi propio hook (`useApiAction`), porque el enunciado pedía solo `fetch` y hooks de React. Con TanStack Query (`useMutation` y `useQuery`) eso viene resuelto y además tendría caché, reintentos y refresco automático, por ejemplo para que el saldo de una cuenta consultada se actualice solo después de una transferencia. Si más adelante las secciones necesitaran compartir estado del cliente (por ejemplo, la cuenta seleccionada), usaría Zustand, que es liviano y no necesita providers; ngneat/elf también serviría, pero su comunidad gira más en torno a Angular. Hoy no hace falta ninguno: cada sección tiene su propio estado local.

5. **Validar en el formulario y probar el frontend.** Validaría los campos antes de enviar (titular vacío, montos inválidos) para no depender solo del error de la API, y agregaría pruebas con Vitest y Testing Library.

6. **Mejor estilos de componentes con mantine.** Agregaría una libreria de componentes que, facilite la creación de inputs personalizados y mejore la visual. Mantine es una libreria muy pontente y muy personalizable
