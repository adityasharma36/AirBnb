import { CreationAttributes, Op } from "sequelize";
import Room from "../db/model/room";


export async function CreateBulkRoom(rooms : CreationAttributes<Room>[]){
    return await Room.bulkCreate(rooms);
}
export async function findLatestDateByRoomCategoryId(roomCategoryId: number) {
        const result = await Room.findOne({
            where: {
                roomCategoryId,
                deletedAt: null
            },
            attributes: ['dateOfAvailability'],
            order: [['dateOfAvailability', 'DESC']]
        });
        
        return result ? result.dateOfAvailability : null;
    }

   export  async function findLatestDatesForAllCategories(): Promise<Array<{roomCategoryId: number, latestDate: Date}>> {
        const results = await Room.findAll({
            where: {
                deletedAt: null
            },
            attributes: [
                'roomCategoryId',
                [Room.sequelize!.fn('MAX', Room.sequelize!.col('date_of_availability')), 'latestDate']
            ],
            group: ['roomCategoryId'],
            raw: true
        });
        
        return results.map((result: any) => ({
            roomCategoryId: result.roomCategoryId,
            latestDate: new Date(result.latestDate)
        }));
    }

export async function findByRoomCategoryIdAndDateRange(roomCategoryId:number,checkInDate:Date,checkOutDate:Date){
    return await Room.findAll({
        where:{
            roomCategoryId,
            bookingId: null,
            dateOfAvailability:{
                [Op.between]:[checkInDate,checkOutDate]
            }
        }
    })
}

export async function updateBookingIdToRoom(bookingId : number,roomIds: number[]){
    return await Room.update({bookingId},{
        where:{
            id:{[Op.in]: roomIds} 
        }
    })
}