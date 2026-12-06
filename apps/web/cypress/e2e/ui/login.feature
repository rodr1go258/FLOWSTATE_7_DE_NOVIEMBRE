# language: es
Característica: Inicio de sesión
  Como usuario de FlowState
  Quiero iniciar sesión con mi correo y contraseña
  Para acceder a mi panel diario

  Escenario: Login con el usuario demo
    Dado que abro la página de inicio
    Cuando ingreso el correo "sofia@flowstate.app" y la contraseña "Flow-Demo-7391-xq"
    Y envío el formulario de login
    Entonces soy redirigido a "/today"
