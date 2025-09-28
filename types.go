package main

type WplacePixel struct {
	PaintedBy Painter `json:"paintedBy"`
	Region    Region  `json:"region"`
}

type Painter struct {
	Id           int    `json:"id"`
	Name         string `json:"name"`
	AllianceId   int    `json:"allianceId"`
	AllianceName string `json:"allianceName"`
	EquippedFlag int    `json:"equippedFlag"`
}

type Region struct {
	Id        int    `json:"id"`
	CityId    int    `json:"cityId"`
	Name      string `json:"name"`
	Number    int    `json:"number"`
	CountryId int    `json:"countryId"`
}
