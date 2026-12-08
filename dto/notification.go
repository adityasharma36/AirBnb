
package dto


//  export interface NotificationDTO{

//     to:string,

//     subject:string,

//     templateid:string,

//     params:Record<string,any>
// Name        string `json:"name" validate:"required,min=2,max=50"`
// 	Description string `json:"description" validate:"required,min=5,max=200"`

// }
type NotificationDTO struct {
	To  string `json:"to" validate:"required"`
	Subject string `json:"subject" validate:"required min= 5,max = 200"`
	TemplateID string `json:"templateid" validate:"required"`
	Params  map[string]any `json:"params"`
}