
import fs from 'fs/promises'

import path from 'path'

import Handlebars from 'handlebars'
import { InternalServerError } from '../utils/errors/app.error'


export async function renderMailTemplate(templateId:string,params:Record<string,any>):Promise<string>{
   
    console.log("insider renderMail template ")
    const templatePath = path.join(__dirname,'mailers',`${templateId}.hbs`)

    console.log("templatePath is :",templatePath)

    try {
        
        const content = await fs.readFile(templatePath,'utf-8');
        console.log("content is ", content);
   
        const finalTemplate = Handlebars.compile(content);

        return finalTemplate(params);
    } catch (error) {
        throw new InternalServerError(`template not found ${error}`)
    }
}