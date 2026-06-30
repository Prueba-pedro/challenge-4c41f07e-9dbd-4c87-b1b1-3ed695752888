# Implementación de un CLI con Cobra en Go

En el dominio de la banca, se requiere desarrollar una herramienta de línea de comandos (CLI) para gestionar operaciones de cuentas bancarias. La herramienta debe permitir crear, leer, actualizar y eliminar cuentas. Los actores involucrados son el 'gerente de cuentas', el 'sistema de gestión de cuentas' y el 'usuario final'. La herramienta debe ser idempotente en la creación de cuentas, con un umbral de 1000 operaciones por segundo. La razón de negocio es mejorar la eficiencia en la gestión de cuentas.

## Informacion General

| Campo | Valor |
|-------|-------|
| **Tema** | Go |
| **Nivel** | trainee-l2 |
| **Tipo** | practical |
| **Tiempo estimado** | 8 horas |

## Fases del Reto

### Fase 0: Configuración del Proyecto

**Objetivo:** Obtener el proyecto base funcional enviando el Código Base a un asistente de IA, que lo analizará, corregirá errores y generará un ZIP listo para usar.

**Tiempo estimado:** 15-30 minutos

**Instrucciones:**

- Asegúrate de tener instalado para ejecutar el proyecto: Un IDE o editor de código.
- Copia todo el contenido del campo **Código Base** de este reto — incluyendo el texto de instrucciones que aparece al inicio.
- Abre un asistente de IA (Claude en claude.ai, ChatGPT o Gemini — se recomienda Claude), pega el contenido copiado en el chat y envíalo.
- El asistente analizará los archivos, corregirá errores y generará un archivo ZIP descargable. Descárgalo y extráelo en la carpeta donde quieras trabajar.
- Verifica que el proyecto arranca sin errores.

**Entregable:** El proyecto compila/arranca sin errores.

<details>
<summary>Pistas de conocimiento</summary>

- Copia el Código Base completo incluyendo el texto de instrucciones al inicio — esas instrucciones le indican al asistente exactamente qué hacer con los archivos.
- Si el asistente no genera el ZIP automáticamente al terminar el análisis, escríbele: "genera el ZIP ahora".
- Si el proyecto tiene errores al arrancar, comparte el mensaje de error con el mismo asistente para que lo corrija.

</details>

### Fase 1: Definición de la estructura de la CLI

**Objetivo:** Definir la estructura básica de la CLI y los comandos disponibles.

**Tiempo estimado:** 2 horas

**Instrucciones:**

- Identificar los comandos necesarios para crear, leer, actualizar y eliminar cuentas.
- Establecer los criterios de aceptación para cada comando.

**Entregable:** Especificación de la estructura de la CLI y los comandos disponibles.

<details>
<summary>Pistas de conocimiento</summary>

- Considera la idempotencia en la creación de cuentas.
- Piensa en la escalabilidad del sistema.

</details>

### Fase 2: Implementación de los comandos básicos

**Objetivo:** Implementar los comandos para crear, leer, actualizar y eliminar cuentas.

**Tiempo estimado:** 4 horas

**Instrucciones:**

- Desarrollar la lógica para cada comando, asegurando la idempotencia en la creación de cuentas.
- Establecer los criterios de aceptación para cada comando implementado.

**Entregable:** CLI funcional con los comandos básicos implementados.

<details>
<summary>Pistas de conocimiento</summary>

- Considera los posibles errores y cómo manejarlos.
- Piensa en la consistencia de los datos.

</details>

### Fase 3: Pruebas y optimización

**Objetivo:** Realizar pruebas y optimizar la CLI para asegurar su funcionamiento correcto y eficiente.

**Tiempo estimado:** 2 horas

**Instrucciones:**

- Desarrollar pruebas unitarias y de integración para cada comando.
- Optimizar la CLI para manejar el umbral de 1000 operaciones por segundo.

**Entregable:** CLI optimizada y con pruebas unitarias y de integración.

<details>
<summary>Pistas de conocimiento</summary>

- Considera el uso de mocks para las pruebas.
- Piensa en la optimización del código para manejar el umbral de operaciones.

</details>

## Dimensiones Evaluadas

- **queEs**: ¿Qué es una CLI y por qué se utiliza en este caso?
- **paraQueSirve**: ¿Para qué sirve cada comando implementado en la CLI?
- **comoSeUsa**: ¿Cómo se utiliza la CLI para gestionar las cuentas?
- **erroresComunes**: ¿Cuáles son los errores comunes que pueden ocurrir al utilizar la CLI y cómo se manejan?
- **queDecisionesImplica**: ¿Qué decisiones implica la implementación de la CLI en términos de idempotencia y escalabilidad?

## Criterios de Evaluacion

- Definición clara de la estructura de la CLI y los comandos disponibles.
- Implementación correcta de los comandos básicos con idempotencia en la creación de cuentas.
- Pruebas unitarias y de integración efectivas para cada comando.
- Optimización de la CLI para manejar el umbral de 1000 operaciones por segundo.

---

*Reto generado automaticamente por Challenge Generator - Pragma*
