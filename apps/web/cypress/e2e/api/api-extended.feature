# language: es
Característica: API de FlowState - cobertura ampliada
  Casos derivados de los requisitos RF-001 a RF-027 y de las reglas de validación del backend.

  Antecedentes:
    Dado que inicio sesión en la API con la cuenta de prueba

  # ---------------- Autenticación (RF-001, RF-002, RF-006, RNF-005) ----------------
  Escenario: Login con contraseña incorrecta devuelve 401
    Cuando hago POST "/api/v1/auth/login" sin sesión y cuerpo:
      """
      {"email":"{{email}}","password":"definitivamente-incorrecta"}
      """
    Entonces la respuesta tiene código 401

  Escenario: Registro con contraseña débil devuelve 400
    Cuando hago POST "/api/v1/auth/register" sin sesión y cuerpo:
      """
      {"email":"debil-{{ts}}@example.com","password":"123","name":"Debil"}
      """
    Entonces la respuesta tiene código 400

  Escenario: Registro con correo inválido devuelve 400
    Cuando hago POST "/api/v1/auth/register" sin sesión y cuerpo:
      """
      {"email":"no-es-un-correo","password":"Flowstate2026!","name":"Invalido"}
      """
    Entonces la respuesta tiene código 400

  Escenario: Login válido devuelve un desafío sin tokens
    Cuando hago POST "/api/v1/auth/login" sin sesión y cuerpo:
      """
      {"email":"{{email}}","password":"{{password}}"}
      """
    Entonces la respuesta tiene código 200
    Y el campo "user.verified" de la respuesta es "true"
    Y el campo "requires_verification" de la respuesta es "true"
    Y el campo "verification_token" de la respuesta es un UUID
    Y el campo "tokens" de la respuesta es "null"

  Escenario: auth/me devuelve el usuario autenticado
    Cuando hago GET "/api/v1/auth/me" con sesión
    Entonces la respuesta tiene código 200
    Y el campo "email" de la respuesta es "{{email}}"

  Escenario: El refresh token emite un nuevo access token
    Cuando hago POST "/api/v1/auth/refresh" sin sesión y cuerpo:
      """
      {"refresh_token":"{{refresh}}"}
      """
    Entonces la respuesta tiene código 200
    Y el campo "access_token" de la respuesta existe

  Escenario: Un token inválido es rechazado
    Cuando hago GET "/api/v1/notes" con un token inválido
    Entonces la respuesta tiene código 401

  Esquema del escenario: Los endpoints protegidos exigen sesión: <ruta>
    Cuando hago GET "<ruta>" sin sesión
    Entonces la respuesta tiene código 401

    Ejemplos:
      | ruta                    |
      | /api/v1/auth/me         |
      | /api/v1/notes           |
      | /api/v1/teams           |
      | /api/v1/goals           |
      | /api/v1/tasks           |
      | /api/v1/graph           |
      | /api/v1/notifications   |

  # ---------------- Notas y wikilinks (RF-013 a RF-019) ----------------
  Escenario: Crear una nota devuelve 201 con identificador UUID
    Cuando hago POST "/api/v1/notes" con sesión y cuerpo:
      """
      {"title":"Nota BDD {{ts}}","content":"Contenido","tags":["bdd"]}
      """
    Entonces la respuesta tiene código 201
    Y el campo "id" de la respuesta es un UUID
    Y el campo "title" de la respuesta es "Nota BDD {{ts}}"
    Y guardo el campo "id" de la respuesta como "nota"

  Escenario: Obtener una nota existente devuelve su título
    Dado que existe una nota llamada "Nota lectura {{ts}}"
    Cuando hago GET "/api/v1/notes/{{nota}}" con sesión
    Entonces la respuesta tiene código 200
    Y el campo "title" de la respuesta es "Nota lectura {{ts}}"

  Escenario: Un wikilink repetido se guarda una sola vez
    Dado que existe una nota con el contenido "Texto con [[Enlace BDD]] y [[Enlace BDD]]"
    Cuando hago GET "/api/v1/notes/{{nota}}/links" con sesión
    Entonces la respuesta tiene código 200
    Y la lista contiene exactamente 1 elementos donde "target_title" es "Enlace BDD"

  Escenario: Actualizar el contenido de una nota
    Dado que existe una nota llamada "Nota edición {{ts}}"
    Cuando hago PATCH "/api/v1/notes/{{nota}}" con sesión y cuerpo:
      """
      {"content":"Contenido actualizado","is_public":false}
      """
    Entonces la respuesta tiene código 200
    Y el campo "content" de la respuesta es "Contenido actualizado"

  Escenario: Eliminar una nota
    Dado que existe una nota llamada "Nota borrar {{ts}}"
    Cuando hago DELETE "/api/v1/notes/{{nota}}" con sesión
    Entonces la respuesta tiene un código 2xx

  Escenario: Una nota inexistente devuelve 404
    Cuando hago GET "/api/v1/notes/00000000-0000-4000-8000-000000000000" con sesión
    Entonces la respuesta tiene código 404

  @skip
  Escenario: Una nota sin título es rechazada
    Cuando hago POST "/api/v1/notes" con sesión y cuerpo:
      """
      {"title":"","content":"sin título"}
      """
    Entonces la respuesta tiene código 400

  @skip
  Escenario: Un título de más de 200 caracteres es rechazado
    Cuando hago POST "/api/v1/notes" con sesión y cuerpo:
      """
      {"title":"{{largo}}","content":"x"}
      """
    Entonces la respuesta tiene código 400

  Escenario: Listar notas con paginación
    Cuando hago GET "/api/v1/notes?limit=5&offset=0" con sesión
    Entonces la respuesta tiene código 200

  # ---------------- Equipos (RF-008, RF-009, RF-012) ----------------
  Escenario: Crear un equipo devuelve 201
    Cuando hago POST "/api/v1/teams" con sesión y cuerpo:
      """
      {"name":"Equipo BDD {{ts}}","description":"Creado por Cypress"}
      """
    Entonces la respuesta tiene código 201
    Y guardo el campo "id" de la respuesta como "equipo"

  Escenario: El propietario aparece en la lista de miembros con nombre y correo
    Dado que existe un equipo llamado "Equipo miembros {{ts}}"
    Cuando hago GET "/api/v1/teams/{{equipo}}/members" con sesión
    Entonces la respuesta tiene código 200
    Y la lista contiene exactamente 1 elementos donde "role" es "owner"

  Escenario: Listar los equipos del usuario
    Cuando hago GET "/api/v1/teams" con sesión
    Entonces la respuesta tiene código 200

  # ---------------- Metas (RF-021, RF-022) ----------------
  Escenario: Crear una meta devuelve 201
    Cuando hago POST "/api/v1/goals" con sesión y cuerpo:
      """
      {"title":"Meta BDD {{ts}}","target":100,"unit":"páginas","description":"Prueba"}
      """
    Entonces la respuesta tiene código 201
    Y guardo el campo "id" de la respuesta como "meta"

  Escenario: Registrar progreso actualiza el avance de la meta
    Dado que existe una meta con objetivo 100
    Cuando hago POST "/api/v1/goals/{{meta}}/progress" con sesión y cuerpo:
      """
      {"amount":40}
      """
    Entonces la respuesta tiene código 200
    Y el campo "current" de la respuesta es "40"

  Escenario: El progreso acumulado no puede superar el objetivo
    Dado que existe una meta con objetivo 100
    Cuando hago POST "/api/v1/goals/{{meta}}/progress" con sesión y cuerpo:
      """
      {"amount":150}
      """
    Entonces la respuesta tiene código 400

  Esquema del escenario: Un avance inválido es rechazado: <monto>
    Dado que existe una meta con objetivo 100
    Cuando hago POST "/api/v1/goals/{{meta}}/progress" con sesión y cuerpo:
      """
      {"amount":<monto>}
      """
    Entonces la respuesta tiene código 400

    Ejemplos:
      | monto |
      | 0     |
      | -5    |

  Esquema del escenario: Una meta inválida es rechazada: <caso>
    Cuando hago POST "/api/v1/goals" con sesión y cuerpo:
      """
      <cuerpo>
      """
    Entonces la respuesta tiene código 400

    Ejemplos:
      | caso               | cuerpo                                         |
      | objetivo cero      | {"title":"Meta","target":0,"unit":"u"}         |
      | objetivo negativo  | {"title":"Meta","target":-10,"unit":"u"}       |
      | sin unidad         | {"title":"Meta","target":10}                   |
      | sin título         | {"title":"","target":10,"unit":"u"}            |

  Escenario: Eliminar una meta
    Dado que existe una meta con objetivo 10
    Cuando hago DELETE "/api/v1/goals/{{meta}}" con sesión
    Entonces la respuesta tiene un código 2xx

  # ---------------- Tareas (RF-023 a RF-025) ----------------
  Escenario: Una tarea nueva comienza en estado todo
    Cuando hago POST "/api/v1/tasks" con sesión y cuerpo:
      """
      {"title":"Tarea BDD {{ts}}"}
      """
    Entonces la respuesta tiene código 201
    Y el campo "status" de la respuesta es "todo"
    Y guardo el campo "id" de la respuesta como "tarea"

  Esquema del escenario: Cambiar una tarea al estado <estado>
    Dado que existe una tarea llamada "Tarea estado {{ts}}"
    Cuando hago PATCH "/api/v1/tasks/{{tarea}}" con sesión y cuerpo:
      """
      {"status":"<estado>"}
      """
    Entonces la respuesta tiene código 200
    Y el campo "status" de la respuesta es "<estado>"

    Ejemplos:
      | estado      |
      | in_progress |
      | done        |

  @skip
  Escenario: Un estado de tarea inválido es rechazado
    Dado que existe una tarea llamada "Tarea inválida {{ts}}"
    Cuando hago PATCH "/api/v1/tasks/{{tarea}}" con sesión y cuerpo:
      """
      {"status":"terminada"}
      """
    Entonces la respuesta tiene código 400

  Escenario: Filtrar tareas por estado incluye la tarea actualizada
    Dado que existe una tarea llamada "Tarea filtro {{ts}}"
    Y la tarea cambia al estado "done"
    Cuando hago GET "/api/v1/tasks?status=done" con sesión
    Entonces la respuesta tiene código 200
    Y la lista contiene exactamente 1 elementos donde "id" es "{{tarea}}"

  Escenario: Una tarea sin título es rechazada
    Cuando hago POST "/api/v1/tasks" con sesión y cuerpo:
      """
      {"title":""}
      """
    Entonces la respuesta tiene código 400

  Escenario: Eliminar una tarea
    Dado que existe una tarea llamada "Tarea borrar {{ts}}"
    Cuando hago DELETE "/api/v1/tasks/{{tarea}}" con sesión
    Entonces la respuesta tiene un código 2xx

  # ---------------- Grafo y notificaciones (RF-020, RF-026) ----------------
  Escenario: El grafo devuelve nodos y aristas
    Cuando hago GET "/api/v1/graph" con sesión
    Entonces la respuesta tiene código 200
    Y el campo "nodes" de la respuesta es una lista
    Y el campo "edges" de la respuesta es una lista

  Escenario: Listar notificaciones
    Cuando hago GET "/api/v1/notifications" con sesión
    Entonces la respuesta tiene código 200

  Escenario: Consultar el perfil del propio usuario
    Cuando hago GET "/api/v1/users/{{userId}}" con sesión
    Entonces la respuesta tiene código 200
