# gofer (v0.1)

<div align="center">
  <img src="img/logo.png" alt="GoBootX Logo" width="180">
</div>



**gofer** es tu asistente personal en la línea de comandos (CLI), escrito en Go y diseñado para simplificar tu flujo de trabajo. Su objetivo principal es **automatizar comandos largos, complejos y repetitivos** que sueles ejecutar en tu terminal día a día (levantar contenedores de Docker, inicializar túneles de Cloudflare, conexiones SSH, etc.). 

Tú le dices a qué "mandado" ir, **gofer** se encarga de la tarea pesada y tú te ahorras tener que recordar sintaxis largas.

---

## Características (v0.1)

En esta primera versión, **gofer** te permite gestionar tus automatizaciones de forma local a través de archivos YAML autogenerados de manera limpia:

* **Creación Interactiva:** Agrega comandos fácilmente con `gofer add`.
* **Argumentos Dinámicos:** Soporte para variables en una sola línea usando plantillas `{{1}}`, `{{2}}`.
* **Formateo Inteligente:** Manejo nativo de comillas y espacios para rutas complejas de Windows/Linux.
* **Listado Limpio:** Visualiza tus automatizaciones registradas en formato tabular con `gofer list` (o el atajo rápido `gofer ls`).
* **Eliminación Segura:** Borra configuraciones que ya no uses con `gofer rm` y obtén un feedback inmediato de tus servicios restantes.

---

## Instalación

Para instalar **gofer** de la manera más rápida y directa como un comando global en tu sistema (solo necesitas tener Go instalado):

```bash
go install github.com/K31NER/gofer@latest
```