import express from 'express';
import { getRoomCategoriesHandler, getRoomCategoryByIdHandler } from '../../controllers/room.controller';

const roomCategoryRouter = express.Router();

roomCategoryRouter.get('/', getRoomCategoriesHandler);
roomCategoryRouter.get('/:id', getRoomCategoryByIdHandler);

export default roomCategoryRouter;
