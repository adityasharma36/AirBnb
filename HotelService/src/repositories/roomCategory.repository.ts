
import logger from "../config/loggerConfig";
import Hotel from "../db/model/room";
import { NotFoundError } from "../utils/errors/users.errors";
import RoomCategory from "../db/model/roomCategory";


export async function findRoomById(id: number) {
    const roomCategory = await RoomCategory.findByPk(id);

    if (!roomCategory) {
        logger.error(`Room category not found: ${id}`);
        throw new NotFoundError(
            `Room category with id ${id} not found`
        );
    }

    return roomCategory;
}

export async function findAllRoomCategories(hotelId?: number) {
    const where: { deletedAt: null; hotelId?: number } = {
        deletedAt: null,
    };
    if (hotelId !== undefined && !Number.isNaN(hotelId)) {
        where.hotelId = hotelId;
    }
    return await RoomCategory.findAll({
        where,
        order: [['id', 'ASC']],
    });
}

export async function findByRoomCategoryIdAndDate(roomCategoryId : number,currentDate:Date){
    return await Hotel.findOne({
        where:{
            roomCategoryId,
            dateOfAvailability:currentDate,
            deletedAt:null
        }
    })
}