package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"YourChoicePLUS/catalogo"
	"YourChoicePLUS/planes"
)

// mostrarDetallePorInterfaz recibe cualquier estructura que cumpla con la interfaz CalculadorPlan.
// Esto demuestra el uso practico de interfaces en el sistema.
func mostrarDetallePorInterfaz(plan planes.CalculadorPlan) {
	fmt.Println(plan.MostrarResumen())
}

func main() {
	lector := bufio.NewScanner(os.Stdin)
	cat := catalogo.NuevoCatalogo()

	fmt.Println("========================================")
	fmt.Println("   BIENVENIDO A YOURCHOICE PLUS (Go)")
	fmt.Println("========================================")

	// Solicitar nombre de usuario con manejo de errores
	var miPlan *planes.PlanPersonalizado
	for {
		fmt.Print("Ingresa tu nombre de usuario: ")
		lector.Scan()
		nombre := lector.Text()

		planCreado, err := planes.NuevoPlan(nombre)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		miPlan = planCreado
		break
	}

	// Menu interactivo principal
	for {
		fmt.Println("\n--- MENU PRINCIPAL ---")
		fmt.Println("1. Ver catalogo de series")
		fmt.Println("2. Agregar serie a mi plan")
		fmt.Println("3. Eliminar serie de mi plan")
		fmt.Println("4. Ver resumen y costo de mi plan")
		fmt.Println("5. Salir")
		fmt.Print("Selecciona una opcion: ")

		lector.Scan()
		opcion := strings.TrimSpace(lector.Text())

		switch opcion {
		case "1":
			cat.MostrarCatalogo()

		case "2":
			cat.MostrarCatalogo()
			fmt.Print("\nIngresa el ID de la serie que deseas agregar: ")
			lector.Scan()
			id, err := strconv.Atoi(strings.TrimSpace(lector.Text()))
			if err != nil {
				fmt.Println("Error: debes ingresar un numero valido.")
				continue
			}

			serie, err := cat.ObtenerSeriePorID(id)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			if err := miPlan.AgregarSerie(serie); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Serie '%s' agregada correctamente.\n", serie.ObtenerNombre())
			}

		case "3":
			fmt.Print("\nIngresa el ID de la serie que deseas eliminar: ")
			lector.Scan()
			id, err := strconv.Atoi(strings.TrimSpace(lector.Text()))
			if err != nil {
				fmt.Println("Error: debes ingresar un numero valido.")
				continue
			}

			if err := miPlan.EliminarSerie(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Serie eliminada del plan correctamente.")
			}

		case "4":
			mostrarDetallePorInterfaz(miPlan)

		case "5":
			fmt.Println("Gracias por usar YourChoice PLUS. Hasta luego!")
			return

		default:
			fmt.Println("Error: opcion no valida, intenta con un numero del 1 al 5.")
		}
	}
}
