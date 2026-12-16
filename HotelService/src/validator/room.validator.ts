import * as z from "zod";

export const roomSchema = z.object({
    roomCategoryId: z.number().int().positive(),

    startDate: z.string().datetime(),

    endDate: z.string().datetime(),

    scheduleType: z.enum([
        "immediately",
        "scheduled"
    ]).default("immediately"),

    scheduledAt: z.string().datetime().optional(),

    priceOverride: z.number().positive().optional(),

})

export const roomAvailbleSchema = z.object({
    roomCategoryId: z.string(),
    checkInDate: z.string(),
    checkOutDate:z.string()
    
})

export const roomBookingUpdateSchema = z.object({
    bookingId:z.number(),
    roomIds:z.array(z.number())
})