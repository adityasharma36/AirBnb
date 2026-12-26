package config

import (
	"database/sql"
	"fmt"


	"goMod/config"

	appError "goMod/utils/errors"

	"github.com/go-sql-driver/mysql"

)



func ConectToDb() (*sql.DB,error){

	cfg := mysql.Config{
    User:             config.GetString("DB_User" , "root"),
    Passwd:           config.GetString("DB_Passwd","1209"),
    Net:              config.GetString("DB_NET","tcp"),
    Addr:             config.GetString("DB_Addr","127.0.0.1:3306"),
    DBName:           config.GetString("DB_Name","auth_dev"),
    ParseTime:        true,
    AllowNativePasswords: true, // Often needed depending on your MySQL version
}

	
	
	db, err :=sql.Open("mysql",cfg.FormatDSN())
	
	if err != nil{
		
		return nil, &appError.DatabaseError{
			Message: "Failed to Connected To DB",
			Err: err,
		};
	}



	ping := db.Ping();

	if ping != nil{
		return nil,&appError.DatabaseError{
			Message: "ping Error occured",
			Err: ping,
		};
	}
	
	fmt.Println("db Connected")
	return  db,nil;

}