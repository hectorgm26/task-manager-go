package main

import "fmt"

type Task struct {
	Id          int
	Title       string
	Description string
	Completed   bool
}

var tasks []*Task // Slice de tareas
var idCounter int

func CreateTask() {

	var title string
	var description string

	fmt.Print("\nIngrese el título de la tarea: ")
	fmt.Scan(&title) // Se usa un puntero para almacenar el valor y evitar errores

	fmt.Print("Ingrese la descripción de la tarea: ")
	fmt.Scan(&description)

	idCounter++ // Para indicar que se ha creado una nueva tarea

	// el & indica que se está creando una referencia a la estructura Task y asi poder almacenarla en el slice tasks sin realizar una copia
	newTask := &Task{
		Id:          idCounter,
		Title:       title,
		Description: description,
		Completed:   false,
	}

	tasks = append(tasks, newTask)
	fmt.Println("Tarea creada con exito")
}

func ListTasks() {

	if len(tasks) == 0 {
		fmt.Println("No hay tareas disponibles.")
		return
	}

	fmt.Println("Lista de tareas")

	for _, task := range tasks {

		// Para mostrar el estado de la tarea a cada una
		status := "Pendiente"

		if task.Completed {
			status = "Completada"
		}

		fmt.Printf("ID: %d, Título: %s, Descripción: %s, Estado: %s\n", task.Id, task.Title, task.Description, status)
	}
}

func UpdateTask() {
	var id int
	fmt.Print("\nIngrese el ID de la tarea que desea modificar: ")
	fmt.Scan(&id)

	for i, _ := range tasks {
		if tasks[i].Id == id {
			tasks[i].Completed = !tasks[i].Completed // Cambia el estado de la tarea, negando su valor actual
			fmt.Println("Tarea actualizada con éxito")
			return
		}
	}

	fmt.Println("Tarea no encontrada")
}

func DeleteTask() {

	var id int
	fmt.Print("\nIngrese el ID de la tarea que desea eliminar: ")
	fmt.Scan(&id)

	for i, task := range tasks {
		if task.Id == id {
			tasks = append(tasks[:i], tasks[i+1:]...) // Elimina la tarea del slice
			fmt.Println("Tarea eliminada con éxito")
			return
		}
	}

	fmt.Println("Tarea no encontrada")
}

func main() {

	for {
		fmt.Println("\nTask Manager")
		fmt.Println("1. Crear Tarea")
		fmt.Println("2. Listar Tareas")
		fmt.Println("3. Actualizar Tarea")
		fmt.Println("4. Eliminar Tarea")
		fmt.Println("5. Salir")
		fmt.Print("Seleccione una opción: ")

		var choice int
		fmt.Scan(&choice) // Se lee la opción del usuario y se usa un puntero para almacenar el valor y evitar errores

		switch choice {
		case 1:
			CreateTask()
		case 2:
			ListTasks()
		case 3:
			UpdateTask()
		case 4:
			DeleteTask()
		case 5:
			fmt.Println("Saliendo...")
			return
		default:
			fmt.Println("Opción inválida, por favor intente de nuevo.")
		}

	}
}
