import { CreationAttributes } from "sequelize";
import RoomCategory from "../db/model/roomCategory";
import { RoomGenerationJob } from "../dto/roomGeneration.dto";
import { CreateBulkRoom } from "../repositories/room.repository";
import { findByRoomCategoryIdAndDate, findRoomById } from "../repositories/roomCategory.repository";
import { BadRequestError, NotFoundError } from "../utils/errors/users.errors";
import Room from "../db/model/room";


export async function generateRoom(jobData: RoomGenerationJob) {

    const roomCategory = await findRoomById(jobData.roomCategoryId);

    if (!roomCategory) {
        throw new NotFoundError(
            `Room category with id ${jobData.roomCategoryId} not found`
        );
    }

    const startDate = new Date(jobData.startDate);
    const endDate = new Date(jobData.endDate);

    if (isNaN(startDate.getTime()) || isNaN(endDate.getTime())) {
        throw new BadRequestError("Invalid date provided");
    }

    if (startDate >= endDate) {
        throw new BadRequestError("Start date must be before end date");
    }

    if (startDate < new Date()) {
        throw new BadRequestError("Start date must be in the future");
    }

    const batchSize = jobData.batchSize || 100;

    if (batchSize <= 0) {
        throw new BadRequestError("Batch size must be greater than zero");
    }

    let totalRoomCreated = 0;
    let totalDatesProcessed = 0;

    const currentDate = new Date(startDate);

    while (currentDate <= endDate) {

        const batchEndDate = new Date(currentDate);

        batchEndDate.setDate(
            batchEndDate.getDate() + batchSize - 1
        );

        if (batchEndDate > endDate) {
            batchEndDate.setTime(endDate.getTime());
        }

        const batchResult = await processDateBatch(
            roomCategory,
            currentDate,
            batchEndDate,
            jobData.priceOverride
        );

        totalRoomCreated += batchResult.roomCreated;
        totalDatesProcessed += batchResult.datesProcessed;

        // Move to the next batch
        currentDate.setTime(batchEndDate.getTime());
        currentDate.setDate(currentDate.getDate() + 1);
    }

    return {
        totalRoomCreated,
        totalDatesProcessed
    };
}
export async function processDateBatch(roomCategory: RoomCategory,startDate : Date,endDate:Date,priceOverride?:number){

    let roomCreated = 0;
    let datesProcessed = 0;
    const roomToCreate: CreationAttributes<Room>[] = [];
    
    const currentDate = new Date(startDate);



    // Select * from room_cateogry where id = ? and date_of_availbilty between ? and ?
    // todo : sequlizer query 

    while(currentDate <= endDate){
        const existingRoom = await findByRoomCategoryIdAndDate(roomCategory.id,currentDate);

        if(!existingRoom){
            roomToCreate.push({
            hotelId: roomCategory.hotelId,
            roomCategoryId: roomCategory.id,
            dateOfAvailability: new Date(currentDate),
            price: priceOverride ?? roomCategory.price,
            createdAt: new Date(),
            updatedAt: new Date(),
            deletedAt: null,
        });
        }
        currentDate.setDate(currentDate.getDate()+1);
        datesProcessed++;
    }

    if(roomToCreate.length> 0){
        await CreateBulkRoom(roomToCreate);
        roomCreated += roomToCreate.length ;
    }
    return {
        roomCreated,
        datesProcessed,
    }

}