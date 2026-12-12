package monerium

// Occupation is a person's occupation on a [PersonalForm]. The set is open:
// the SDK sends any value as given, and codes Monerium adds later work
// without an SDK update. The constants reflect the values observed on
// 2026-12-12.
type Occupation string

const (
	// OccupationStudent means the person is a student.
	OccupationStudent Occupation = "OCCUPATION_STUDENT"
	// OccupationEmployed means the person is employed.
	OccupationEmployed Occupation = "OCCUPATION_EMPLOYED"
	// OccupationSelfEmployed means the person is self-employed.
	OccupationSelfEmployed Occupation = "OCCUPATION_SELF_EMPLOYED"
	// OccupationUnemployed means the person is unemployed.
	OccupationUnemployed Occupation = "OCCUPATION_UNEMPLOYED"
	// OccupationRetired means the person is retired.
	OccupationRetired Occupation = "OCCUPATION_RETIRED"
)

// Profession is the field a person works in, on a [PersonalForm]. The set
// is open: the SDK sends any value as given, and codes Monerium adds later
// work without an SDK update. The constants reflect the values observed on
// 2026-12-12.
type Profession string

const (
	// ProfessionAccountancy is accountancy.
	ProfessionAccountancy Profession = "PROFESSION_ACCOUNTANCY"
	// ProfessionAdministrative is administrative work.
	ProfessionAdministrative Profession = "PROFESSION_ADMINISTRATIVE"
	// ProfessionAgriculture is agriculture.
	ProfessionAgriculture Profession = "PROFESSION_AGRICULTURE"
	// ProfessionArtsEntertainmentMedia is arts, entertainment and media.
	ProfessionArtsEntertainmentMedia Profession = "PROFESSION_ARTS_ENTERTAINMENT_MEDIA"
	// ProfessionBrokerDealer is broker-dealer work.
	ProfessionBrokerDealer Profession = "PROFESSION_BROKER_DEALER"
	// ProfessionCateringHospitalityTourism is catering, hospitality and tourism.
	ProfessionCateringHospitalityTourism Profession = "PROFESSION_CATERING_HOSPITALITY_TOURISM"
	// ProfessionCharity is charity work.
	ProfessionCharity Profession = "PROFESSION_CHARITY"
	// ProfessionConstructionRealEstate is construction and real estate.
	ProfessionConstructionRealEstate Profession = "PROFESSION_CONSTRUCTION_REAL_ESTATE"
	// ProfessionDealerHighValueGoods is dealing in high-value goods.
	ProfessionDealerHighValueGoods Profession = "PROFESSION_DEALER_HIGH_VALUE_GOODS"
	// ProfessionDealerPreciousMetals is dealing in precious metals.
	ProfessionDealerPreciousMetals Profession = "PROFESSION_DEALER_PRECIOUS_METALS"
	// ProfessionEducation is education.
	ProfessionEducation Profession = "PROFESSION_EDUCATION"
	// ProfessionEmergencyServices is the emergency services.
	ProfessionEmergencyServices Profession = "PROFESSION_EMERGENCY_SERVICES"
	// ProfessionExtractiveIndustry is the extractive industry.
	ProfessionExtractiveIndustry Profession = "PROFESSION_EXTRACTIVE_INDUSTRY"
	// ProfessionFinancialServicesBanking is banking.
	ProfessionFinancialServicesBanking Profession = "PROFESSION_FINANCIAL_SERVICES_BANKING"
	// ProfessionFinancialServicesInsurance is insurance.
	ProfessionFinancialServicesInsurance Profession = "PROFESSION_FINANCIAL_SERVICES_INSURANCE"
	// ProfessionFinancialServicesOther is other financial services.
	ProfessionFinancialServicesOther Profession = "PROFESSION_FINANCIAL_SERVICES_OTHER"
	// ProfessionFinancialServicesPrivateBanking is private banking.
	ProfessionFinancialServicesPrivateBanking Profession = "PROFESSION_FINANCIAL_SERVICES_PRIVATE_BANKING"
	// ProfessionGambling is gambling.
	ProfessionGambling Profession = "PROFESSION_GAMBLING"
	// ProfessionGovernment is government.
	ProfessionGovernment Profession = "PROFESSION_GOVERNMENT"
	// ProfessionHealthCare is health care.
	ProfessionHealthCare Profession = "PROFESSION_HEALTH_CARE"
	// ProfessionInformationTechnology is information technology.
	ProfessionInformationTechnology Profession = "PROFESSION_INFORMATION_TECHNOLOGY"
	// ProfessionLegal is legal work.
	ProfessionLegal Profession = "PROFESSION_LEGAL"
	// ProfessionManufacturing is manufacturing.
	ProfessionManufacturing Profession = "PROFESSION_MANUFACTURING"
	// ProfessionMarketing is marketing.
	ProfessionMarketing Profession = "PROFESSION_MARKETING"
	// ProfessionMilitary is the military.
	ProfessionMilitary Profession = "PROFESSION_MILITARY"
	// ProfessionMoneyServiceBusiness is a money service business.
	ProfessionMoneyServiceBusiness Profession = "PROFESSION_MONEY_SERVICE_BUSINESS"
	// ProfessionPensioner means the person is a pensioner.
	ProfessionPensioner Profession = "PROFESSION_PENSIONER"
	// ProfessionPublicProcurement is public procurement.
	ProfessionPublicProcurement Profession = "PROFESSION_PUBLIC_PROCUREMENT"
	// ProfessionRetailSales is retail sales.
	ProfessionRetailSales Profession = "PROFESSION_RETAIL_SALES"
)

// AnnualIncome is a person's annual income band, in euros, on a
// [PersonalForm]. The set is open: the SDK sends any value as given, and
// codes Monerium adds later work without an SDK update. The constants
// reflect the values observed on 2026-12-12.
type AnnualIncome string

const (
	// AnnualIncomeUnder10K is under 10,000.
	AnnualIncomeUnder10K AnnualIncome = "ANNUAL_INCOME_UNDER_10K"
	// AnnualIncomeFrom10KTo50K is from 10,000 to 50,000.
	AnnualIncomeFrom10KTo50K AnnualIncome = "ANNUAL_INCOME_FROM_10K_TO_50K"
	// AnnualIncomeFrom50KTo150K is from 50,000 to 150,000.
	AnnualIncomeFrom50KTo150K AnnualIncome = "ANNUAL_INCOME_FROM_50K_TO_150K"
	// AnnualIncomeFrom150KTo300K is from 150,000 to 300,000.
	AnnualIncomeFrom150KTo300K AnnualIncome = "ANNUAL_INCOME_FROM_150K_TO_300K"
	// AnnualIncomeMoreThan300K is more than 300,000.
	AnnualIncomeMoreThan300K AnnualIncome = "ANNUAL_INCOME_MORE_THAN_300K"
)

// LegalForm is a company's legal form on a [CorporateForm]. The set is
// open: the SDK sends any value as given, and codes Monerium adds later work
// without an SDK update. The constants reflect the values observed on
// 2026-12-12.
type LegalForm string

const (
	// LegalFormPublicLimited is a public limited company.
	LegalFormPublicLimited LegalForm = "LEGAL_FORM_PUBLIC_LIMITED"
	// LegalFormPrivateLimited is a private limited company.
	LegalFormPrivateLimited LegalForm = "LEGAL_FORM_PRIVATE_LIMITED"
	// LegalFormPartnerships is a partnership.
	LegalFormPartnerships LegalForm = "LEGAL_FORM_PARTNERSHIPS"
	// LegalFormSoleTradersProprietorships is a sole trader or proprietorship.
	LegalFormSoleTradersProprietorships LegalForm = "LEGAL_FORM_SOLE_TRADERS_PROPRIETORSHIPS"
	// LegalFormPublicAuthorities is a public authority.
	LegalFormPublicAuthorities LegalForm = "LEGAL_FORM_PUBLIC_AUTHORITIES"
	// LegalFormNonProfit is a non-profit organization.
	LegalFormNonProfit LegalForm = "LEGAL_FORM_NON_PROFIT"
	// LegalFormBranches is a branch of another company.
	LegalFormBranches LegalForm = "LEGAL_FORM_BRANCHES"
	// LegalFormOther is any other legal form.
	LegalFormOther LegalForm = "LEGAL_FORM_OTHER"
)

// CorporatePurpose is what a company plans to use its account for, on a
// [CorporateForm]. The set is open: the SDK sends any value as given, and
// codes Monerium adds later work without an SDK update. The constants
// reflect the values observed on 2026-12-12.
type CorporatePurpose string

const (
	// CorporatePurposeCollectingPayments is collecting payments.
	CorporatePurposeCollectingPayments CorporatePurpose = "PURPOSE_COLLECTING_PAYMENTS"
	// CorporatePurposePayingForGoods is paying for goods.
	CorporatePurposePayingForGoods CorporatePurpose = "PURPOSE_PAYING_FOR_GOODS"
	// CorporatePurposeBuySellCryptoCurrencies is buying and selling
	// cryptocurrencies.
	CorporatePurposeBuySellCryptoCurrencies CorporatePurpose = "PURPOSE_BUY_SELL_CRYPTO_CURRENCIES"
	// CorporatePurposeEngageInDefi is engaging in decentralized finance.
	CorporatePurposeEngageInDefi CorporatePurpose = "PURPOSE_ENGAGE_IN_DEFI"
	// CorporatePurposeOther is any other purpose.
	CorporatePurposeOther CorporatePurpose = "PURPOSE_OTHER"
)
