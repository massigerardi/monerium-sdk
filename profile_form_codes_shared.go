package monerium

// FundOrigin is where the funds come from, on a [PersonalForm] or a
// [CorporateForm]. Personal and corporate forms have different codes, except
// [FundOriginLoan], which both have. The set is open: the SDK sends any value
// as given, and codes Monerium adds later work without an SDK update. The
// constants reflect the values observed on 2026-12-12.
type FundOrigin string

const (
	// FundOriginSalary is a salary. Personal forms only.
	FundOriginSalary FundOrigin = "FUND_ORIGIN_SALARY"
	// FundOriginDividends is dividends. Personal forms only.
	FundOriginDividends FundOrigin = "FUND_ORIGIN_DIVIDENDS"
	// FundOriginInheritance is an inheritance. Personal forms only.
	FundOriginInheritance FundOrigin = "FUND_ORIGIN_INHERITANCE"
	// FundOriginSavings is savings. Personal forms only.
	FundOriginSavings FundOrigin = "FUND_ORIGIN_SAVINGS"
	// FundOriginInvestment is an investment. Personal forms only.
	FundOriginInvestment FundOrigin = "FUND_ORIGIN_INVESTMENT"
	// FundOriginGift is a gift. Personal forms only.
	FundOriginGift FundOrigin = "FUND_ORIGIN_GIFT"
	// FundOriginMining is crypto mining. Personal forms only.
	FundOriginMining FundOrigin = "FUND_ORIGIN_MINING"
	// FundOriginRealEstate is real estate. Personal forms only.
	FundOriginRealEstate FundOrigin = "FUND_ORIGIN_REAL_ESTATE"
	// FundOriginLoan is a loan. Personal and corporate forms.
	FundOriginLoan FundOrigin = "FUND_ORIGIN_LOAN"
	// FundOriginRevenue is revenue. Corporate forms only.
	FundOriginRevenue FundOrigin = "FUND_ORIGIN_REVENUE"
	// FundOriginProfitDividends is profit or dividends. Corporate forms only.
	FundOriginProfitDividends FundOrigin = "FUND_ORIGIN_PROFIT_DIVIDENDS"
	// FundOriginInvestments is investments. Corporate forms only.
	FundOriginInvestments FundOrigin = "FUND_ORIGIN_INVESTMENTS"
	// FundOriginCustomerFunds is customers' funds. Corporate forms only.
	FundOriginCustomerFunds FundOrigin = "FUND_ORIGIN_CUSTOMER_FUNDS"
	// FundOriginThirdPartiesFunds is third parties' funds. Corporate forms
	// only.
	FundOriginThirdPartiesFunds FundOrigin = "FUND_ORIGIN_THIRD_PARTIES_FUNDS"
)

// MonthlyTurnover is the expected monthly turnover band, in euros, on a
// [PersonalForm] or a [CorporateForm]. Personal and corporate forms have
// different codes. The set is open: the SDK sends any value as given, and
// codes Monerium adds later work without an SDK update. The constants
// reflect the values observed on 2026-12-12.
type MonthlyTurnover string

const (
	// MonthlyTurnoverUnder10K is under 10,000. Personal forms only.
	MonthlyTurnoverUnder10K MonthlyTurnover = "TURNOVER_UNDER_10K"
	// MonthlyTurnover10KTo50K is 10,000 to 50,000. Personal forms only.
	MonthlyTurnover10KTo50K MonthlyTurnover = "TURNOVER_10K_TO_50K"
	// MonthlyTurnover50KTo150K is 50,000 to 150,000. Personal forms only.
	MonthlyTurnover50KTo150K MonthlyTurnover = "TURNOVER_50K_TO_150K"
	// MonthlyTurnover150KTo500K is 150,000 to 500,000. Personal forms only.
	MonthlyTurnover150KTo500K MonthlyTurnover = "TURNOVER_150K_TO_500K"
	// MonthlyTurnoverMoreThan500K is more than 500,000. Personal forms only.
	MonthlyTurnoverMoreThan500K MonthlyTurnover = "TURNOVER_MORE_THAN_500K"
	// MonthlyTurnoverUnder100K is under 100,000. Corporate forms only.
	MonthlyTurnoverUnder100K MonthlyTurnover = "TURNOVER_UNDER_100K"
	// MonthlyTurnover100KTo250K is 100,000 to 250,000. Corporate forms only.
	MonthlyTurnover100KTo250K MonthlyTurnover = "TURNOVER_100K_TO_250K"
	// MonthlyTurnoverMoreThan250K is more than 250,000. Corporate forms only.
	MonthlyTurnoverMoreThan250K MonthlyTurnover = "TURNOVER_MORE_THAN_250K"
)

// MonthlyTransactionCount is the expected number of transactions a month,
// on a [PersonalForm] or a [CorporateForm]. Personal and corporate forms
// have different codes. The set is open: the SDK sends any value as given,
// and codes Monerium adds later work without an SDK update. The constants
// reflect the values observed on 2026-12-12.
type MonthlyTransactionCount string

const (
	// MonthlyTransactionCountUnder5 is under 5. Personal forms only.
	MonthlyTransactionCountUnder5 MonthlyTransactionCount = "TRANSACTION_COUNT_UNDER_5"
	// MonthlyTransactionCount5To50 is 5 to 50. Personal forms only.
	MonthlyTransactionCount5To50 MonthlyTransactionCount = "TRANSACTION_COUNT_5_TO_50"
	// MonthlyTransactionCount50To100 is 50 to 100. Personal forms only.
	MonthlyTransactionCount50To100 MonthlyTransactionCount = "TRANSACTION_COUNT_50_TO_100"
	// MonthlyTransactionCount100To200 is 100 to 200. Personal forms only.
	MonthlyTransactionCount100To200 MonthlyTransactionCount = "TRANSACTION_COUNT_100_TO_200"
	// MonthlyTransactionCountMoreThan200 is more than 200. Personal forms only.
	MonthlyTransactionCountMoreThan200 MonthlyTransactionCount = "TRANSACTION_COUNT_MORE_THAN_200"
	// MonthlyTransactionCountUnder100 is under 100. Corporate forms only.
	MonthlyTransactionCountUnder100 MonthlyTransactionCount = "TRANSACTION_COUNT_UNDER_100"
	// MonthlyTransactionCount100To250 is 100 to 250. Corporate forms only.
	MonthlyTransactionCount100To250 MonthlyTransactionCount = "TRANSACTION_COUNT_100_TO_250"
	// MonthlyTransactionCountMoreThan250 is more than 250. Corporate forms only.
	MonthlyTransactionCountMoreThan250 MonthlyTransactionCount = "TRANSACTION_COUNT_MORE_THAN_250"
)

// Activity is an activity on a [PersonalForm] (what the person plans to use
// the account for) or a [CorporateForm] (the company's business). Personal
// and corporate forms have different codes, except [ActivityOther], which
// both have. The set is open: the SDK sends any value as given, and codes
// Monerium adds later work without an SDK update. The constants reflect the
// values observed on 2026-12-12.
type Activity string

const (
	// ActivityCommerceSelling is selling goods or services. Personal forms only.
	ActivityCommerceSelling Activity = "ACTIVITY_COMMERCE_SELLING"
	// ActivityCommerceBuying is buying goods or services. Personal forms only.
	ActivityCommerceBuying Activity = "ACTIVITY_COMMERCE_BUYING"
	// ActivityInvestingCrypto is investing in crypto. Personal forms only.
	ActivityInvestingCrypto Activity = "ACTIVITY_INVESTING_CRYPTO"
	// ActivityOther is any other activity, described in
	// PersonalForm.ActivityOther. Personal and corporate forms.
	ActivityOther Activity = "ACTIVITY_OTHER"
	// ActivityAccommodationFoodTravel is accommodation, food and travel.
	// Corporate forms only.
	ActivityAccommodationFoodTravel Activity = "ACTIVITY_ACCOMMODATION_FOOD_TRAVEL"
	// ActivityAccountingLegalConsultancy is accounting, legal and
	// consultancy. Corporate forms only.
	ActivityAccountingLegalConsultancy Activity = "ACTIVITY_ACCOUNTING_LEGAL_CONSULTANCY"
	// ActivityAdultEntertainment is adult entertainment. Corporate forms only.
	ActivityAdultEntertainment Activity = "ACTIVITY_ADULT_ENTERTAINMENT"
	// ActivityAdvertising is advertising. Corporate forms only.
	ActivityAdvertising Activity = "ACTIVITY_ADVERTISING"
	// ActivityAgriculture is agriculture. Corporate forms only.
	ActivityAgriculture Activity = "ACTIVITY_AGRICULTURE"
	// ActivityArtsEntertainment is arts and entertainment. Corporate forms only.
	ActivityArtsEntertainment Activity = "ACTIVITY_ARTS_ENTERTAINMENT"
	// ActivityCharity is charity. Corporate forms only.
	ActivityCharity Activity = "ACTIVITY_CHARITY"
	// ActivityConstruction is construction. Corporate forms only.
	ActivityConstruction Activity = "ACTIVITY_CONSTRUCTION"
	// ActivityDealerHighValueGoods is dealing in high-value goods. Corporate
	// forms only.
	ActivityDealerHighValueGoods Activity = "ACTIVITY_DEALER_HIGH_VALUE_GOODS"
	// ActivityEcommerce is e-commerce. Corporate forms only.
	ActivityEcommerce Activity = "ACTIVITY_ECOMMERCE"
	// ActivityEducation is education. Corporate forms only.
	ActivityEducation Activity = "ACTIVITY_EDUCATION"
	// ActivityExtractiveIndustry is the extractive industry. Corporate forms
	// only.
	ActivityExtractiveIndustry Activity = "ACTIVITY_EXTRACTIVE_INDUSTRY"
	// ActivityGambling is gambling. Corporate forms only.
	ActivityGambling Activity = "ACTIVITY_GAMBLING"
	// ActivityHealthServices is health services. Corporate forms only.
	ActivityHealthServices Activity = "ACTIVITY_HEALTH_SERVICES"
	// ActivityManufacturing is manufacturing. Corporate forms only.
	ActivityManufacturing Activity = "ACTIVITY_MANUFACTURING"
	// ActivityMarketplace is running a marketplace. Corporate forms only.
	ActivityMarketplace Activity = "ACTIVITY_MARKETPLACE"
	// ActivityMedia is media. Corporate forms only.
	ActivityMedia Activity = "ACTIVITY_MEDIA"
	// ActivityMultiLevelMarketing is multi-level marketing. Corporate forms
	// only.
	ActivityMultiLevelMarketing Activity = "ACTIVITY_MULTI_LEVEL_MARKETING"
	// ActivityPersonalInvestment is personal investment. Corporate forms only.
	ActivityPersonalInvestment Activity = "ACTIVITY_PERSONAL_INVESTMENT"
	// ActivityPublicSector is the public sector. Corporate forms only.
	ActivityPublicSector Activity = "ACTIVITY_PUBLIC_SECTOR"
	// ActivityRealEstate is real estate. Corporate forms only.
	ActivityRealEstate Activity = "ACTIVITY_REAL_ESTATE"
	// ActivityRetail is retail. Corporate forms only.
	ActivityRetail Activity = "ACTIVITY_RETAIL"
	// ActivitySocialWork is social work. Corporate forms only.
	ActivitySocialWork Activity = "ACTIVITY_SOCIAL_WORK"
	// ActivitySoftwareTechnology is software and technology. Corporate forms
	// only.
	ActivitySoftwareTechnology Activity = "ACTIVITY_SOFTWARE_TECHNOLOGY"
	// ActivityTelecom is telecommunications. Corporate forms only.
	ActivityTelecom Activity = "ACTIVITY_TELECOM"
	// ActivityTransportation is transportation. Corporate forms only.
	ActivityTransportation Activity = "ACTIVITY_TRANSPORTATION"
	// ActivityUtilities is utilities. Corporate forms only.
	ActivityUtilities Activity = "ACTIVITY_UTILITIES"
	// ActivityCryptoServices is crypto services. Corporate forms only.
	ActivityCryptoServices Activity = "ACTIVITY_CRYPTO_SERVICES"
	// ActivityFinancialInstitution is a financial institution. Corporate
	// forms only.
	ActivityFinancialInstitution Activity = "ACTIVITY_FINANCIAL_INSTITUTION"
)
