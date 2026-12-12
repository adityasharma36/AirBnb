import { CreationAttributes } from "sequelize";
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