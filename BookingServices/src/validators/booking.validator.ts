
import {z} from 'zod'

export const bookingSchema = z.object({
    
    userId:z.number(),
    hotelId:z.number(),
    bookingAmount:z.number(),
    roomCategoryId: z.number(),
    totalGuest: z.number().int().positive().optional(),
    checkInDate: z.string(),
    checkOutDate : z.string()
    
})