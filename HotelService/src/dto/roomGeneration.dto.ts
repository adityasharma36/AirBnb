
import z from "zod";



export const roomGenerationRequestSchema = z.object(
    {
        roomCategoryId : z.number().positive(),
        startDate : z.string().datetime(),
        endDate : z.string().datetime(),
        scheduleType : z.enum(['immediately','scheduled']).default('immediately'),
        scheduledAt : z.string().datetime().optional(),
        priceOverride :z.number().positive().optional(),
    }
)

export const RoomGenerationJobSchema = z.object(
    {
        roomCategoryId : z.number().positive(),
        startDate : z.string().datetime(),
        endDate : z.string().datetime(),
        priceOverride :z.number().positive().optional(),
        batchSize : z.number().positive().default(100)
    }
)
export type RoomGenerationJob = z.infer<typeof RoomGenerationJobSchema>;
export type roomGenerationRequest = z.infer<typeof roomGenerationRequestSchema>;
export interface roomGenerateResponse{
    success : boolean,
    totalRoomCreated : number,
    totalDatesprocessed : number,
    errors : string[],
    jobId : string
}