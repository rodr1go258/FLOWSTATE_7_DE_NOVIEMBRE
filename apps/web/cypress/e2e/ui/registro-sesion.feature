# language: es
Característica: Registro, verificación y sesión
  Cubre RF-001, RF-002 y RF-003 sobre la interfaz (backend simulado de la web).

  Escenario: Registro y verificación llevan al usuario a hoy
    Dado que abro la página de bienvenida
    Cuando me registro con el nombre "Usuario BDD" y una contraseña válida
    Entonces estoy en la pantalla de verificación y veo mi correo
    Cuando ingreso el código "123456" y verifico
    Entonces soy redirigido a "/today"

  Escenario: Un código incompleto deja deshabilitado el botón de verificar
    Dado que abro la página de bienvenida
    Cuando me registro con el nombre "Usuario Corto" y una contraseña válida
    Y ingreso el código "123"
    Entonces el botón de verificar está deshabilitado

  Escenario: La pantalla de bienvenida ofrece iniciar sesión y registrarse
    Dado que abro la página de bienvenida
    Entonces veo los botones "Sign In" y "Sign Up"

  Escenario: Sin sesión, la raíz redirige a la bienvenida
    Dado que abro la página de inicio
    Entonces soy redirigido a "/welcome"

  Esquema del escenario: Navegar a <sección> con sesión no cierra la sesión
    Dado que inicié sesión como el usuario demo
    Cuando voy a la sección "<sección>"
    Entonces sigo dentro de la aplicación en "<sección>"

    Ejemplos:
      | sección    |
      | /today     |
      | /knowledge |
      | /team      |
