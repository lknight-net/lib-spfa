package response_spfa

type ResponseBalance struct {
	Success bool    `json:"success"`
	Balance float64 `json:"balance"`
}

type ResponseCookieSuccessfully struct {
	Success bool `json:"success"`
	Results struct {
		Id          int    `json:"id"`
		Mobile      bool   `json:"mobile"`
		UserAgent   string `json:"user_agent"`
		Fingerprint struct {
		} `json:"fingerprint"`
		Cookies struct {
			Adcc            string `json:"_adcc"`
			Avisc           string `json:"_avisc"`
			BuyerLocationId string `json:"buyer_location_id"`
			HU              string `json:"h_u"`
			Luri            string `json:"luri"`
			PowChallenge    string `json:"pow_challenge"`
			PowSolved       string `json:"pow_solved"`
			SrvId           string `json:"srv_id"`
			Sx              string `json:"sx"`
			U               string `json:"u"`
			V               string `json:"v"`
		} `json:"cookies"`
	} `json:"results"`
}

type ResponseCookieFailed struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
type ResponseUnblockCookie struct {
	Success bool `json:"success"`
	Results struct {
		Cookies struct {
			Adcc            string `json:"_adcc"`
			Avisc           string `json:"_avisc"`
			BuyerLocationId string `json:"buyer_location_id"`
			CaptchaSolved   string `json:"captcha_solved"`
			HU              string `json:"h_u"`
			Luri            string `json:"luri"`
			PowChallenge    string `json:"pow_challenge"`
			PowSolved       string `json:"pow_solved"`
			SrvId           string `json:"srv_id"`
			Sx              string `json:"sx"`
			U               string `json:"u"`
			V               string `json:"v"`
		} `json:"cookies"`
		Id int `json:"id"`
	} `json:"results"`
}
