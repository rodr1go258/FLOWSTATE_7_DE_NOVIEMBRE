# language: es
Característica: Conocimiento y equipos
  Como usuario autenticado
  Quiero crear notas y equipos
  Para organizar mi trabajo colaborativo

  Antecedentes:
    Dado que inicié sesión como el usuario demo

  Escenario: Crear una nota con wikilink
    Cuando voy a la sección "/knowledge"
    Y creo una nota con título "Nota BDD" y contenido "Enlace a [[otras notas]]"
    Entonces la nota "Nota BDD" aparece guardada

  Escenario: Crear un equipo e invitar un miembro
    Cuando voy a la sección "/team"
    Y creo el equipo "Equipo BDD"
    Y invito al miembro "miembro.bdd@flowstate.app" como mentor
    Entonces la invitación queda pendiente y no veo el correo "miembro.bdd@flowstate.app" entre los miembros
