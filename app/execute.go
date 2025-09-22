package app

import (
	"log"
	"net/http"

	"github.com/akifkadioglu/starter/app/infra/cache"
	"github.com/akifkadioglu/starter/app/infra/database"
	"github.com/akifkadioglu/starter/app/shared"
	infra "github.com/akifkadioglu/starter/app/infra/http"
)

func Execute() {
	shared.InitI18n()
	shared.InitTokenAuth(
		shared.ReadConfigValue().JwtSecret,
	)

	cache.InitRedis(
		shared.ReadConfigValue().Redis.Host,
		shared.ReadConfigValue().Redis.Port,
		shared.ReadConfigValue().Redis.Password,
		shared.ReadConfigValue().Redis.DB,
	)

	database.InitDB(
		shared.ReadConfigValue().Database.Host,
		shared.ReadConfigValue().Database.Port,
		shared.ReadConfigValue().Database.User,
		shared.ReadConfigValue().Database.Password,
		shared.ReadConfigValue().Database.Name,
		shared.ReadConfigValue().Database.SSLMode,
	)

	mux := infra.SetupRouter(
		shared.ReadConfigValue().AllowOrigins,
		shared.ReadConfigValue().AllowMethods,
		shared.ReadConfigValue().AllowHeaders,
	)

	if err := http.ListenAndServe(":3000", mux); err != nil {

		panic(err)
	}
	log.Println("Server is running on port 3000")
}
