# language: es
Característica: Diseño responsivo (REQ-NF-01)
  Las pantallas no deben desbordarse horizontalmente en móviles y tablets.

  Esquema del escenario: La bienvenida no se desborda en <ancho>x<alto>
    Dado que uso un dispositivo de <ancho>x<alto>
    Cuando abro la página "/welcome"
    Entonces la página no tiene desbordamiento horizontal

    Ejemplos:
      | ancho | alto |
      | 360   | 800  |
      | 390   | 844  |
      | 768   | 1024 |
      | 1280  | 720  |

  Esquema del escenario: La sección <sección> no se desborda en <ancho>x<alto>
    Dado que uso un dispositivo de <ancho>x<alto>
    Y que inicié sesión como el usuario demo
    Cuando abro la página "<sección>"
    Entonces la página no tiene desbordamiento horizontal

    Ejemplos:
      | sección    | ancho | alto |
      | /today     | 390   | 844  |
      | /knowledge | 390   | 844  |
      | /team      | 390   | 844  |
      | /today     | 768   | 1024 |
      | /knowledge | 768   | 1024 |
      | /team      | 768   | 1024 |
