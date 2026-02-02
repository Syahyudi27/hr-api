package models

type Country struct {
    CountryID   string `gorm:"primaryKey;column:country_id;type:char(2)" json:"country_id"`
    CountryName string `gorm:"column:country_name;type:varchar(40)" json:"country_name"`
    RegionID    uint   `gorm:"column:region_id" json:"region_id"`                      
    Region      Region `gorm:"foreignKey:RegionID;references:RegionID" json:"region"`
	BaseModel
}

func (Country) TableName() string {return "hr.countries"}