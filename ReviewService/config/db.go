package config

import (
	"database/sql"
	"fmt"

	"github.com/go-sql-driver/mysql"
)

func ConnectToDB() (*sql.DB,error){

	cfg := mysql.Config{

		User : GetString("DB_User","root"),
		Passwd : GetString("DB_Password","1209"),
		Net:  GetString("DB_NET","tcp"),
		Addr : GetString("DB_Addr", GetString("DB_Address","127.0.0.1:3306")),
		DBName : GetString("DB_Name","Review_DB"),

	}

	db,err := sql.Open("mysql",cfg.FormatDSN())

	if err != nil{

		return nil,err
		
	};

	ping := db.Ping();

	if ping != nil{
		return nil,ping
	}
	fmt.Println("DB Connnected");
	return db,nil;
}