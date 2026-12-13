package main

import (
    "bufio"
    "context"
    "flag"
    "fmt"
    "log"
    "net/http"
    "os"
    "os/signal"
    "strconv"
    "strings"
    "syscall"
    "time"

    "YourChoicePLUS/api"
    "YourChoicePLUS/catalogo"
    "YourChoicePLUS/concurrencia"
    "YourChoicePLUS/planes"
)

// mostrarDetallePorInterfaz recibe cualquier estructura que cumpla con la interfaz CalculadorPlan.
// Demuestra polimorfismo real con PlanPersonalizado y PlanFamiliar (Unidad 3).
func mostrarDetallePorInterfaz(plan planes.CalculadorPlan) {
    fmt.Println(plan.MostrarResumen())
}

// separarIDs permite ingresar uno o varios IDs separados por espacios, comas o punto y coma.
func separarIDs(entrada string) []string {
    return strings.FieldsFunc(entrada, func(r rune) bool {
        return r == ' ' || r == ',' || r == ';' || r == '\t'
    })
}

func ejecutarCLI(cat *catalogo.Catalogo, aud *concurrencia.MonitorAuditoria) {
    lector := bufio.NewScanner(os.Stdin)

    fmt.Println("========================================")
    fmt.Println("   BIENVENIDO A YOURCHOICE PLUS (Go)")
    fmt.Println("========================================")

    // Elegir tipo de plan para demostrar polimorfismo en consola
    var miPlan planes.CalculadorPlan
    for {
        fmt.Print("Ingresa tu nombre de usuario: ")
        lector.Scan()
        nombre := lector.Text()

        fmt.Print("Tipo de plan (1 = Personalizado, 2 = Familiar 15% dto.): ")
        lector.Scan()
        tipo := strings.TrimSpace(lector.Text())

        if tipo == "2" {
            fmt.Print("Numero de perfiles (2 a 5): ")
            lector.Scan()
            perfiles, errConv := strconv.Atoi(strings.TrimSpace(lector.Text()))
            if errConv != nil {
                fmt.Println("Error: debes ingresar un numero valido de perfiles.")
                continue
            }
            planFam, err := planes.NuevoPlanFamiliar(nombre, perfiles)
            if err != nil {
                fmt.Println("Error:", err)
                continue
            }
            miPlan = planFam
            aud.Registrar("CLI_CREAR_PLAN", planes.InspeccionarPlan(miPlan))
            break
        }

        planCreado, err := planes.NuevoPlan(nombre)
        if err != nil {
            fmt.Println("Error:", err)
            continue
        }
        miPlan = planCreado
        aud.Registrar("CLI_CREAR_PLAN", planes.InspeccionarPlan(miPlan))
        break
    }

    // Menu interactivo principal
    for {
        fmt.Println("\n--- MENU PRINCIPAL ---")
        fmt.Println("1. Ver catalogo de series")
        fmt.Println("2. Agregar una o varias series a mi plan")
        fmt.Println("3. Eliminar una o varias series de mi plan")
        fmt.Println("4. Ver resumen y costo de mi plan")
        fmt.Println("5. Probar notificaciones concurrentes (Goroutines)")
        fmt.Println("6. Salir")
        fmt.Print("Selecciona una opcion: ")

        lector.Scan()
        opcion := strings.TrimSpace(lector.Text())

        switch opcion {
        case "1":
            cat.MostrarCatalogo()

        case "2":
            cat.MostrarCatalogo()
            fmt.Print("\nIngresa uno o varios IDs separados por espacio o coma (ej. 1 2 3 4 7 10): ")
            lector.Scan()
            tokens := separarIDs(lector.Text())
            if len(tokens) == 0 {
                fmt.Println("Error: debes ingresar al menos un ID valido.")
                continue
            }

            for _, token := range tokens {
                id, err := strconv.Atoi(token)
                if err != nil {
                    fmt.Printf("Error con '%s': no es un numero valido.\n", token)
                    continue
                }

                serie, err := cat.ObtenerSeriePorID(id)
                if err != nil {
                    fmt.Printf("Error con ID %d: %v\n", id, err)
                    continue
                }

                if err := miPlan.AgregarSerie(serie); err != nil {
                    fmt.Printf("Error con '%s' (ID %d): %v\n", serie.Nombre(), id, err)
                } else {
                    aud.Registrar("CLI_AGREGAR_SERIE", serie.Nombre())
                    fmt.Printf("Serie '%s' (ID %d) agregada correctamente.\n", serie.Nombre(), id)
                }
            }

        case "3":
            fmt.Print("\nIngresa uno o varios IDs a eliminar separados por espacio o coma (ej. 1 3): ")
            lector.Scan()
            tokens := separarIDs(lector.Text())
            if len(tokens) == 0 {
                fmt.Println("Error: debes ingresar al menos un ID valido.")
                continue
            }

            for _, token := range tokens {
                id, err := strconv.Atoi(token)
                if err != nil {
                    fmt.Printf("Error con '%s': no es un numero valido.\n", token)
                    continue
                }

                if err := miPlan.EliminarSerie(id); err != nil {
                    fmt.Printf("Error con ID %d: %v\n", id, err)
                } else {
                    aud.Registrar("CLI_ELIMINAR_SERIE", "Serie ID "+strconv.Itoa(id))
                    fmt.Printf("Serie ID %d eliminada del plan correctamente.\n", id)
                }
            }

        case "4":
            mostrarDetallePorInterfaz(miPlan)

        case "5":
            usuarios := []string{miPlan.Usuario(), "Admin UIDE", "Soporte YourChoice"}
            mensajes := concurrencia.ProcesarNotificacionesConcurrentes(
                usuarios,
                "Tu plan en YourChoice PLUS esta actualizado.",
            )
            fmt.Println("\n===== NOTIFICACIONES CONCURRENTES =====")
            for _, msg := range mensajes {
                fmt.Println("-", msg)
            }

        case "6":
            fmt.Println("Gracias por usar YourChoice PLUS. Hasta luego!")
            return

        default:
            fmt.Println("Error: opcion no valida, intenta con un numero del 1 al 6.")
        }
    }
}

func main() {
    modoCLI := flag.Bool("cli", false, "Ejecutar en modo interactivo de consola")
    puerto := flag.String("puerto", "8080", "Puerto HTTP para el servidor de Servicios Web")
    flag.Parse()

    cat := catalogo.NuevoCatalogo()
    aud := concurrencia.NuevoMonitorAuditoria(128)
    defer aud.Cerrar()

    if *modoCLI {
        ejecutarCLI(cat, aud)
        return
    }

    servidorAPI := api.NuevoServidor(cat, aud)
    httpSrv := &http.Server{
        Addr:              ":" + *puerto,
        Handler:           servidorAPI.Handler(),
        ReadHeaderTimeout: 5 * time.Second,
    }

    aud.Registrar("INICIO_SERVIDOR", "Servidor REST iniciado en puerto "+*puerto)

    go func() {
        fmt.Printf("YourChoice PLUS API activa en http://localhost:%s\n", *puerto)
        fmt.Println("Usa 'go run . -cli' si deseas abrir el menu interactivo de consola.")
        if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("Error iniciando servidor HTTP: %v", err)
        }
    }()

    // Apagado ordenado ante Ctrl+C (SIGINT / SIGTERM)
    senales := make(chan os.Signal, 1)
    signal.Notify(senales, os.Interrupt, syscall.SIGTERM)
    <-senales

    fmt.Println("\nCerrando servidor YourChoice PLUS...")
    ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancelar()
    _ = httpSrv.Shutdown(ctx)
}