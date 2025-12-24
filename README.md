# 📝 Task Manager CLI - Go

Sistema de gestión de tareas por consola desarrollado en Go. CRUD completo para crear, listar, actualizar y eliminar tareas desde la terminal.

## 📋 Descripción

Task Manager es una aplicación de línea de comandos que permite administrar tareas de forma simple y eficiente. Implementa todas las operaciones CRUD (Create, Read, Update, Delete) utilizando estructuras de datos en memoria.

## ✨ Características

- ✅ **Crear tareas** con título y descripción
- 📖 **Listar todas las tareas** con su estado
- 🔄 **Actualizar estado** de tareas (Pendiente ↔ Completada)
- 🗑️ **Eliminar tareas** por ID
- 🎯 Interfaz de usuario intuitiva por consola
- 💾 Gestión en memoria con slices de Go

## 🚀 Instalación y Uso

### Prerrequisitos

- Go 1.16 o superior instalado
- Terminal o línea de comandos

### Clonar el repositorio

```bash
git clone https://github.com/tu-usuario/task-manager-go.git
cd task-manager-go
```

### Ejecutar la aplicación

```bash
go run main.go
```

### Compilar el ejecutable

```bash
go build -o task-manager main.go
./task-manager
```

## 🎮 Uso de la Aplicación

Al ejecutar el programa, verás el siguiente menú:

```
Task Manager
1. Crear Tarea
2. Listar Tareas
3. Actualizar Tarea
4. Eliminar Tarea
5. Salir
Seleccione una opción:
```

### 1. Crear Tarea

Permite agregar una nueva tarea al sistema.

```
Ingrese el título de la tarea: ComprarVíveres
Ingrese la descripción de la tarea: IrAlSupermercado
Tarea creada con exito
```

### 2. Listar Tareas

Muestra todas las tareas con su información completa.

```
Lista de tareas
ID: 1, Título: ComprarVíveres, Descripción: IrAlSupermercado, Estado: Pendiente
ID: 2, Título: EstudiarGo, Descripción: RevisarConcurrencia, Estado: Completada
```

### 3. Actualizar Tarea

Cambia el estado de una tarea entre Pendiente y Completada.

```
Ingrese el ID de la tarea que desea modificar: 1
Tarea actualizada con éxito
```

### 4. Eliminar Tarea

Elimina permanentemente una tarea del sistema.

```
Ingrese el ID de la tarea que desea eliminar: 1
Tarea eliminada con éxito
```

### 5. Salir

Finaliza la ejecución del programa.

## 🏗️ Estructura del Código

### Struct Task

```go
type Task struct {
    Id          int
    Title       string
    Description string
    Completed   bool
}
```

Representa una tarea con:
- **Id**: Identificador único autoincremental
- **Title**: Título de la tarea
- **Description**: Descripción detallada
- **Completed**: Estado (true = completada, false = pendiente)

### Variables Globales

```go
var tasks []*Task  // Slice de punteros a tareas
var idCounter int  // Contador para IDs únicos
```

### Funciones Principales

| Función | Descripción |
|---------|-------------|
| `CreateTask()` | Crea una nueva tarea |
| `ListTasks()` | Lista todas las tareas |
| `UpdateTask()` | Cambia el estado de una tarea |
| `DeleteTask()` | Elimina una tarea por ID |
| `main()` | Bucle principal del menú |

## 💡 Conceptos de Go Implementados

### 1. Structs
Uso de estructuras para modelar datos complejos.

### 2. Punteros
```go
newTask := &Task{...}  // Crear puntero a struct
tasks = append(tasks, newTask)  // Almacenar referencia
```

### 3. Slices
```go
var tasks []*Task  // Slice dinámico de punteros
tasks = append(tasks, newTask)  // Añadir elementos
```

### 4. Range
```go
for i, task := range tasks {
    // Iterar sobre el slice
}
```

### 5. Slice Manipulation
```go
// Eliminar elemento del slice
tasks = append(tasks[:i], tasks[i+1:]...)
```

### 6. Control de Flujo
- Switch para el menú
- For infinito para el loop principal
- Condicionales para validaciones

## 🔧 Detalles Técnicos

### Uso de Punteros

El programa utiliza punteros (`[]*Task`) en lugar de valores para:
- ✅ Evitar copias innecesarias de structs
- ✅ Modificar directamente las tareas en memoria
- ✅ Mejor rendimiento con estructuras grandes

### Gestión de IDs

```go
idCounter++  // Incrementa antes de asignar
newTask := &Task{
    Id: idCounter,
    // ...
}
```

Los IDs son únicos y secuenciales, comenzando desde 1.

### Actualización de Estado

```go
tasks[i].Completed = !tasks[i].Completed  // Toggle booleano
```

Invierte el valor actual del estado con el operador NOT (`!`).

### Eliminación de Tareas

```go
tasks = append(tasks[:i], tasks[i+1:]...)
```

Técnica de slice manipulation:
1. `tasks[:i]` → elementos antes del índice
2. `tasks[i+1:]...` → elementos después del índice (spread operator)
3. Los combina en un nuevo slice sin el elemento eliminado

## ⚠️ Limitaciones Actuales

- 📌 No hay persistencia de datos (se pierden al cerrar)
- 📌 Entrada de texto no admite espacios (usar CamelCase)
- 📌 Sin validación exhaustiva de entradas
- 📌 Sin búsqueda o filtrado de tareas
- 📌 Sin edición de título o descripción

## 🚀 Mejoras Futuras

- [ ] Persistencia con archivos JSON
- [ ] Soporte para espacios en título/descripción
- [ ] Búsqueda y filtrado de tareas
- [ ] Edición completa de tareas
- [ ] Fechas de creación y vencimiento
- [ ] Categorías o etiquetas
- [ ] Exportar/Importar tareas
- [ ] Interfaz con colores en terminal

## 📚 Aprendizaje

Este proyecto es ideal para practicar:
- ✅ Operaciones CRUD básicas
- ✅ Manipulación de slices en Go
- ✅ Trabajo con structs y punteros
- ✅ Entrada/salida por consola
- ✅ Control de flujo y bucles
- ✅ Organización de código en funciones

## 🤝 Contribuciones

Las contribuciones son bienvenidas. Para cambios importantes:

1. Fork el proyecto
2. Crea una rama (`git checkout -b feature/mejora`)
3. Commit tus cambios (`git commit -m 'Añadir mejora'`)
4. Push a la rama (`git push origin feature/mejora`)
5. Abre un Pull Request

## 📄 Licencia

Este proyecto es de código abierto y está disponible bajo la [Licencia MIT](LICENSE).

## 👤 Autor

Desarrollado como proyecto de práctica para aprender Go.

---

**Nota**: Este es un proyecto educativo enfocado en aprender los fundamentos de Go. No está diseñado para uso en producción.

---

⭐ Si te fue útil este proyecto, considera darle una estrella en GitHub
