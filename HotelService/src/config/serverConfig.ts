import dotenv from 'dotenv'


type serverType = {
    PORT:number
    REDIS_SERVER_URL:string
    JOB_QUEUE:string
    JOB_PAYLOAD:string
    ROOM_CRON:string
}

function configLoading(){
    dotenv.config();
}

configLoading();

type dbType = {
    USERNAME:string
    PASSWORD:string
    DATABASE:string
    HOST:string
 
}


export const serverConfig:serverType ={

    PORT:Number(process.env.PORT) || 3001,
     REDIS_SERVER_URL: process.env.REDIS_SERVER_URL || "",
     JOB_QUEUE: process.env.JOB_QUEUE || "",
     JOB_PAYLOAD: process.env.MAILER_PAYLOAD || "",
     ROOM_CRON:process.env.ROOM_CRON || "*/1 * * * *'"
}

export const dbConfig:dbType = {
    USERNAME:process.env.DB_USER || "",
    PASSWORD: process.env.DB_PASSWORD || "",
    DATABASE: process.env.DB_NAME || "",
    HOST: process.env.DB_HOST || "",
   
}