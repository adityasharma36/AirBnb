
import {z} from 'zod'

export const bookingSchema = z.object({
    
    userId:z.number(),
    hotelId:z.number(),
    bookingAmount:z.number(),
    roomCategoryId: z.number(),
    checkInDate: z.string(),
    checkOutDate : z.string()
    
})