

import Redis from "ioredis";

import { serverConfig } from "./serverConfig";
import { InternalError } from "../utils/errors/users.errors";


function connectToRedis(){

    try {
        let connection:Redis;
        return () => {
            if(!connection){
                connection = new Redis(serverConfig.REDIS_SERVER_URL,{
                     maxRetriesPerRequest :null
                });
                return connection;
            }
            return connection;
        }
    } catch (error) {
        console.log("Redis Failed");
        throw new InternalError("Faild to connect")
    }
}

export const getRedisConfigObje = connectToRedis();