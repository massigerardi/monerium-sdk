package monerium

// PersonalForm is the onboarding form of a personal profile, submitted with
// [Client.UpdateProfileForm]. Every field except ActivityOther is required
// and always sent, so a false boolean is sent as false. The SDK does not
// validate the codes.
type PersonalForm struct {
	// Occupation is the person's occupation.
	Occupation Occupation `json:"occupation"`
	// Profession is the field the person works in.
	Profession Profession `json:"profession"`
	// FundOrigin is where the person's funds come from.
	FundOrigin FundOrigin `json:"fundOrigin"`
	// AnnualIncome is the person's annual income band.
	AnnualIncome AnnualIncome `json:"annualIncome"`
	// MonthlyTurnover is the expected monthly turnover band.
	MonthlyTurnover MonthlyTurnover `json:"monthlyTurnover"`
	// MonthlyTransactionCount is the expected number of transactions a month.
	MonthlyTransactionCount MonthlyTransactionCount `json:"monthlyTransactionCount"`
	// Activities are what the person plans to use the account for.
	Activities []Activity `json:"activities"`
	// ActivityOther describes the activity when Activities holds
	// [ActivityOther]. An empty ActivityOther is not sent.
	ActivityOther string `json:"activityOther,omitempty"`
	// PublicFunction is whether the person holds a prominent public function.
	PublicFunction bool `json:"publicFunction"`
	// FundOwner is whether the person owns the funds.
	FundOwner bool `json:"fundOwner"`
	// USCitizen is whether the person is a US citizen.
	USCitizen bool `json:"usCitizen"`
	// USTaxPerson is whether the person is a US tax person.
	USTaxPerson bool `json:"usTaxPerson"`
	// TIN is the person's tax identification number.
	TIN string `json:"tin"`
	// TaxResidenceCountry is the person's country of tax residence as an
	// ISO 3166-1 alpha-2 code, such as "GB".
	TaxResidenceCountry string `json:"taxResidenceCountry"`
}

// CorporateForm is the onboarding form of a corporate profile, submitted
// with [Client.UpdateProfileForm]. Every field except LegalForm is required
// and always sent. The SDK does not validate the codes.
type CorporateForm struct {
	// Service describes the company's service.
	Service string `json:"service"`
	// LegalForm is the company's legal form. An empty LegalForm is not sent.
	LegalForm LegalForm `json:"legalForm,omitempty"`
	// Purpose is what the company plans to use the account for.
	Purpose CorporatePurpose `json:"purpose"`
	// Activity is the company's business activity.
	Activity Activity `json:"activity"`
	// FundOrigin is where the company's funds come from.
	FundOrigin FundOrigin `json:"fundOrigin"`
	// MonthlyTurnover is the expected monthly turnover band.
	MonthlyTurnover MonthlyTurnover `json:"monthlyTurnover"`
	// MonthlyTransactionCount is the expected number of transactions a month.
	MonthlyTransactionCount MonthlyTransactionCount `json:"monthlyTransactionCount"`
}
