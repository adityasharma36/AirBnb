import { roomBookingIdToRoomDTO } from "../dto/room.dto";
import { findByRoomCategoryIdAndDateRange, updateBookingIdToRoom } from "../repositories/room.repository";
import { findAllRoomCategories, findRoomById } from "../repositories/roomCategory.repository";


export async function getAvailbleRoomService(roomCategoryId:number,checkInDate:string,checkOutDate:string){
    const response = await findByRoomCategoryIdAndDateRange(roomCategoryId,new Date(checkInDate), new Date(checkOutDate) );
    return response;
}
export async function updateBookingIdToRoomService(bookingDetail:roomBookingIdToRoomDTO){
    const response = await updateBookingIdToRoom(bookingDetail.bookingId,bookingDetail.roomIds);
    return response;
}

export async function getRoomCategoriesService(hotelId?: number) {
    return await findAllRoomCategories(hotelId);
}

export async function getRoomCategoryByIdService(id: number) {
    return await findRoomById(id);
}