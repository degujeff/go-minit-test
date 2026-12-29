package main

import (
	"fmt"
	"log"
	"os"
	"training/configs/database"
	"training/configs/time/environment"
	"training/routes"

	"github.com/alecthomas/kingpin"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

// ไม่ควร
// เเยกการ auto migrate database
// การ run sctipt ข้อมูลบางอย่าง
func main() {

	cli := kingpin.New("training-mini-project", "this cli tool managing project.")
	startCmd := cli.Command("start", "run the web server.")
	migrateCmd := cli.Command("migrate", "run database automigrate.")

	chosen, err := cli.Parse(os.Args[1:])
	if err != nil {
		fmt.Println(err)
	}
	switch chosen {
	case startCmd.FullCommand():

		app := fiber.New()
		app.Use(logger.New())

		if err := environment.LoadEnv(); err != nil {
			fmt.Println(err)
			return
		}

		if _, err := database.ConnectDatabase(); err != nil {
			log.Fatal(err)
		}

		routes.IndexRoute(app)
		appListen := fmt.Sprintf("%s:%s", os.Getenv("HOST"), os.Getenv("PORT"))
		log.Fatal(app.Listen(appListen))

	case migrateCmd.FullCommand():
		if err := environment.LoadEnv(); err != nil {
			fmt.Println(err)
			return
		}
		db, err := database.ConnectDatabase()
		if err != nil {
			log.Fatal(err)
		}
		if err := database.MigrateDatabase(db); err != nil {
			log.Fatal(err)
		}
	}

	// app := fiber.New()
	// //เปิด log ดู ว่า request ที่เข้ามา
	// app.Use(logger.New())
	//โหลดค่าจาก env
	// if err := environment.LoadEnv(); err != nil {
	// 	fmt.Println(err)
	// 	return
	// }

	// 	r.IndexRoute(app)
	// 	appListen := fmt.Sprintf("%s:%s", os.Getenv("Host"), os.Getenv("PORT"))
	// 	log.Fatal(app.Listen(appListen))
}
