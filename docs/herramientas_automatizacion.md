# Herramientas de automatización

## Gestor de dependencias

**Elegido: `go mod`.** Es el gestor de dependencias oficial de Go y es el el
  estándar del lenguaje desde Go 1.16. Otras herramientas anteriores como `dep`, `glide`,
  `godep` quedaron obsoletas.

## Gestor de tareas

Las herramientas que he comparado son `xc`, `rex`, `1build` y `grog`. Finalmente `make` al estar ya instalado en la mayoría de entornos linux.

### Tiempos de instalación de cada gestor

Los tiempos se han mediod con hyperfine para poder tomar una media de varias ejecuciones, en mi caso 3. xc y rex se instalan con `go install` y 1build y grog con el binario de su repositorio correspondiente.

| Herramienta | Media | σ | Mín – Máx | Memoria |
|---|---|---|---|---|
| xc v0.9.9 | 9.604 s | 0.376 s | 9.213 – 9.963 s | 281.8 MiB |
| rex v0.5.0 | 5.559 s | 1.667 s | 4.448 – 7.475 s | 282.5 MiB |
| 1build v1.10.4 | 1.034 s | 0.297 s | 0.770 – 1.355 s | 14.0 MiB |
| grog v0.50.0 | 16.885 s | 3.442 s | 13.059 – 19.729 s | 13.8 MiB |

![Medición de instalación](../imagenes/instalacion.png)
