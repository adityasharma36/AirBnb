import axios from "axios"
import { serverConfig } from "../config"

const getHotelServiceBaseUrl = () => serverConfig.HOTEL_SERVICE_API.replace(/\/+$/, "");

export const getAvailbleRoom = async(roomCategoryId:number,checkInDate:string,checkOutDate:string) => {
    const response = await axios.get(`${getHotelServiceBaseUrl()}/rooms/available`,{
        params:{
            roomCategoryId:roomCategoryId,
            checkInDate:checkInDate,
            checkOutDate:checkOutDate
        }
    })
    return response.data;
}
export const updateBookingIdToRoom = async (bookingId:number,roomIds:number[]) =>{
    const response = await axios.post(`${getHotelServiceBaseUrl()}/rooms/update`,{
        bookingId,
        roomIds
    })
    return response.data
}