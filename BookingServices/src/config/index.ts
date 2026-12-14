// This file contains all the basic configuration logic for the app server to work
import dotenv from 'dotenv';

type ServerConfig = {
    PORT: number
    REDIS_SERVER_URL:string
    LOCK_TTL:number
    HOTEL_SERVICE_API:string
}

function loadEnv() {
    dotenv.config();
    console.log(`Environment variables loaded`);
}

loadEnv();

export const serverConfig: ServerConfig = {
    PORT: Number(process.env.PORT) || 3001,
    REDIS_SERVER_URL:process.env.REDIS_SERVER_URL || 'redis://localhost:6379',
    LOCK_TTL:Number(process.env.LOCK_TTL) || 5000,
    HOTEL_SERVICE_API:process.env.HOTEL_SERVICE_API || ""
};