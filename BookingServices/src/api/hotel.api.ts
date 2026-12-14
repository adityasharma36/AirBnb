import axios from "axios"
import { serverConfig } from "../config"


export const getAvailbleRoom = async(roomCategoryId:number,checkInDate:string,checkOutDate:string) => {
    const response = await axios.get(`${serverConfig.HOTEL_SERVICE_API}/rooms/available`,{
        params:{
            roomCategoryId:roomCategoryId,
            checkInDate:checkInDate,
            checkOutDate:checkOutDate
        }
    })
    return response.data;
}
export const updateBookingIdToRoom = async (bookingId:number,roomIds:number[]) =>{
    const response = await axios.post(`${serverConfig.HOTEL_SERVICE_API}/rooms/update`,{
        params:{
            bookingId,
            roomIds
        }
    })
    return response.data
}