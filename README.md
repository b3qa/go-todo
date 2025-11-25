# Proyecto: API REST TODO en GO

## Descripción del proyecto

El siguiente es una prueba de concepto para una API REST que permite crear listas de pendientes (TODO list). El mismo cuenta con un sistema de autenticación de usuario usando JWT
y realiza las operaciones CRUD básicas para el manejo de la lista. Actualmente hace uso de lo siguiente:

* Backend: [Go](https://go.dev/)
  * [Gin Web Framework](https://gin-gonic.com/es/)
  * [Ent. ORM](https://entgo.io/)
* Base de datos: [PostgreSQL](https://www.postgresql.org/) versión 15 en adelante.

---

## ¿Por qué este proyecto?

El objetivo era crear un ejemplo sencillo del uso de los frameworks en Go para la construcción de servicios Web REST. Si bien existe amplia documentación y casos de uso
de ambos frameworks por separado, es muy poco el contenido en línea que aplique ambos.

---

## Instalación

1. Clona este repositorio en tu ambiente local

``` bash
git clone https://github.com/b3qa/go-todo.git
```

3. Entra al repositorio del proyecto

``` bash
cd go-todo
```

4. Descarga las dependencias del proyecto

``` bash
go get
```

5. Este proyecto utiliza Atlas para migraciones con versionamiento y está incluido en el repositorio bajo /ent/migrate los scripts necesarios para aplicar la primera migración a la base de datos (ver más información en la sección de migraciones).

``` bash
atlas migrate apply --dir "file://ent/migrate/migrations" --url "postgres://postgres:password@localhost:5432/todos?search_path=public&sslmode=disable"
```

6. Renombrar el archivo env.example &rarr; .env y cambiar los valores para que se ajusten a tu ambiente local.

``` bash
mv env.example .env
```

7. Ejecutar el proyecto

``` bash
go run .
```

---

## Uso

Con el programa en ejecución se pueden realizar llamadas, lo recomendado sería ejecutar primero el servicio register para darse de alta en el servicio, seguido del servicio de login
para obtener el token JWT necesario para realizar las consultas

### Ejemplo de flujo básico usando CURL

#### Registro

``` bash
curl -X POST -H "Content-Type: application/json" -d '{"email":"admin@example.com","password":"admin"}' http://localhost:8080/api/v1/auth/register
```

#### Login

``` bash
curl -X POST -H "Content-Type: application/json" -d '{"email":"admin@example.com","password":"admin"}' http://localhost:8080/api/v1/auth/login
```

#### Respuesta de ejemplo, usar `access_token` para la autorización

``` json
{
  "code": "SUCCESS",
  "message": "Success",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhY2Nlc3NfdXVpZCI6Ijg0OWRlNWU5LTliMGUtNGNmMi1hYTU2LTQ1YmY0Nzg2NGUyYiIsImF1dGhvcml6ZWQiOnRydWUsImV4cCI6MTc2MzkyODc5OSwidXNlcl9pZCI6MX0.8a_GBxK-S4af4PHa0aOu5oOn98h_Eh75fIiWVmzP5V0",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhY2Nlc3NfdXVpZCI6IjBjNGMzNTgxLTYyMjctNGQ0Zi1hNGZiLTE3OWIwYzM1NjRjYSIsImF1dGhvcml6ZWQiOnRydWUsImV4cCI6MTc2NDUzMjY5OSwidXNlcl9pZCI6MX0.9Ml8paHT18Rwd7NpJwicwXG96zplTZZ5JQsOMFHyE7Q"
  }
}
```

#### Añadir tarea a tu lista de tareas

``` bash
curl -X POST -H "Content-Type: application/json" -H "Authorization: Bearer <access_token>" -d '{"task": "Hola TODO"}' http://localhost:8080/api/v1/todos
```

---

## Migración versionada

Para el manejo de las migraciones se ha usado la herramienta [Atlas](https://atlasgo.io/getting-started), que es la recomendada por `ent.` para realizar estas tareas. Más información sobre el versionamiento se puede consultar
en este sitio: [Migración versionada (en inglés)](https://entgo.io/docs/versioned-migrations/)

---

## Pendientes

Sé que te gustan las listas de pendientes, así que metí una lista de pendientes en mi proyecto de lista de pendientes para que puedas programar tareas pendientes mientras programas tareas pendientes

 :x: Swagger (autogenerar de ser posible)
 
 :x: Pruebas unitarias
 
 :x: Implementar Refresh Token (actualmente tengo adelantada una versión funcionando con refresh token, pero está pero estaría pendiente de pruebas y ajustes para este proyecto)

 :x: Implementar Redis para manejo de expiración y bloqueo de token
 
 :x: CI/CD

 :x: FAQ

---

## FAQ

En construcción :construction_worker:

---

## Agradecimientos

* La estructura básica de para este proyecto lo aprendí en este repositorio: [Golang Gin boilerplate v2](https://github.com/Massad/gin-boilerplate)
* Tutoriales - Gin: [Gin quickstart](https://gin-gonic.com/es/docs/quickstart/)
* Tutoriales - Ent.: [Getting started (en inglés)](https://entgo.io/docs/getting-started)
