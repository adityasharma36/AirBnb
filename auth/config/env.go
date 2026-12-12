package config

import (

	"os"
	"strconv"
	appError "goMod/utils/errors"
	"github.com/joho/godotenv"
)

func Load() error{
	 
	err := godotenv.Load();

	if err != nil {
		return &appError.InternalError{
			Message: "failed to load Enviroment Varible",
			Err: err,
		}
	}
	return nil;
}

func GetString(key string , fallback string)  string{



	value, ok := os.LookupEnv(key);



	if !ok{
		return fallback;
	}

	return value
}

func GetInt(key string,fallback int) int{
	value,ok := os.LookupEnv(key);

	if !ok{
		return fallback;
	}

	intValue, err := strconv.Atoi(value);

	if err != nil {
		return fallback;
	}

	return intValue;

}