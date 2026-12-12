import Redis from "ioredis";
import { Redlock } from "@sesamecare-oss/redlock";
import { serverConfig } from ".";


function connectToRedist(){
    try {

       let connnection:Redis;

       return ()=>{
        if(!connnection){
            connnection = new Redis(serverConfig.REDIS_SERVER_URL,{
             maxRetriesPerRequest :null
            });
            return connnection
        }
            return connnection;
        
       }
         
    } catch (error) {
        console.log('Redis Failed')
        throw new Error("Redis Failed to connect");
    }
}

export const getRedisConnObj = connectToRedist();

export const redlock = new Redlock([getRedisConnObj()],{
 
    driftFactor: 0.01,

    retryCount: 10,

    retryDelay: 200,

    retryJitter: 200,

})