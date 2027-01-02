# Milestones
## Milestone 0: Modelización del problema
El objetivo es modelizar el problema, para ello, a partir de [HU001] se aplicará la metodología domain driven design que dará como resultado un modelado válido del problema mediante código.

Será válido si se ha aplicado la metodología correctamente y se han aplicado las buenas prácticas tanto en los commits como en la generación del código mediante issues.
## Milestone 1: Implementación de la lógica de negocio
Se partirá del modelo creado a partir de la [HU001]. A partir de las peticiones de las clientas, se propondrá una planificación semanal que respete su disponibilidad y el horario de Eva, intentando reducir el tiempo perdido en los cambios de equipamiento. Se desarrollará mediante Test Driven Development, ampliando el modelo obtenido en el Milestone 0.

Se ralizará la validación de los datos con los que se planifica, la comprobación de que una cita cabe sin solaparse con otra, el cálculo del tiempo perdido en los cambios de equipamiento y finalmente la propuesta de una planificación semanal que menos tiempo pierde.

Será válido si los tests demuestran que se cumplen estos requisitos(el problema de la HU001), todos se superan al ejecutar `rex test` y se han mantenido las buenas prácticas.