# language: es
Característica: API de FlowState
  Como cliente de la API
  Quiero consumir los endpoints REST
  Para verificar el contrato del backend

  Escenario: La API responde saludable
    Cuando consulto GET "/healthz"
    Entonces el código de respuesta es 200

  Escenario: Los endpoints protegidos exigen autenticación
    Cuando consulto GET "/api/v1/notes" sin token
    Entonces el código de respuesta es 401

  Escenario: Una sesión verificada permite listar notas
    Dado que tengo una sesión de la cuenta de prueba en la API
    Cuando consulto GET "/api/v1/notes" con token
    Entonces el código de respuesta es 200

  Escenario: Crear una meta con progreso
    Dado que tengo una sesión de la cuenta de prueba en la API
    Cuando creo una meta "Meta BDD API" con objetivo 10
    Y registro progreso de 4 en la meta
    Entonces la meta tiene progreso 4
