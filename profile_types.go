package monerium

// SectionState is the state of one section of a profile, such as its
// details or its form. The set is open: states Monerium adds later decode
// unchanged, so keep a default branch when switching on a SectionState. The
// constants reflect the values observed on 2026-12-12.
type SectionState string

const (
	// SectionStateIncomplete means the section is missing required data.
	SectionStateIncomplete SectionState = "incomplete"
	// SectionStatePending means the section is waiting for Monerium to review it.
	SectionStatePending SectionState = "pending"
	// SectionStateApproved means Monerium approved the section.
	SectionStateApproved SectionState = "approved"
	// SectionStateRejected means Monerium rejected the section.
	SectionStateRejected SectionState = "rejected"
)

// VerificationState is the state of one verification of a profile. The set
// is open: states Monerium adds later decode unchanged, so keep a default
// branch when switching on a VerificationState. The constants reflect the
// values observed on 2026-12-12.
type VerificationState string

const (
	// VerificationStateIncomplete means the verification is missing data.
	VerificationStateIncomplete VerificationState = "incomplete"
	// VerificationStatePending means the verification is waiting for review.
	VerificationStatePending VerificationState = "pending"
	// VerificationStateReview means Monerium is reviewing the verification.
	VerificationStateReview VerificationState = "review"
	// VerificationStateApproved means Monerium approved the verification.
	VerificationStateApproved VerificationState = "approved"
	// VerificationStateRejected means Monerium rejected the verification.
	VerificationStateRejected VerificationState = "rejected"
)

// VerificationKind is what a profile verification checks. Personal and
// corporate profiles have different kinds, except [VerificationKindSourceOfFunds],
// which both have. The set is open: kinds Monerium adds later decode
// unchanged, so keep a default branch when switching on a VerificationKind.
// The constants reflect the values observed on 2026-12-12.
type VerificationKind string

const (
	// VerificationKindIDDocument checks an identity document. Personal
	// profiles, and the people of a corporate profile when submitted with a
	// PersonID ([VerificationUpdate]).
	VerificationKindIDDocument VerificationKind = "idDocument"
	// VerificationKindFacialSimilarity checks the person's face against the
	// identity document. Personal profiles only.
	VerificationKindFacialSimilarity VerificationKind = "facialSimilarity"
	// VerificationKindProofOfResidency checks the person's address. Personal
	// profiles, and the people of a corporate profile when submitted with a
	// PersonID ([VerificationUpdate]).
	VerificationKindProofOfResidency VerificationKind = "proofOfResidency"
	// VerificationKindSourceOfFunds checks where the funds come from. Personal
	// and corporate profiles.
	VerificationKindSourceOfFunds VerificationKind = "sourceOfFunds"
	// VerificationKindCorporateName checks the company name. Corporate
	// profiles only.
	VerificationKindCorporateName VerificationKind = "corporateName"
	// VerificationKindCorporateAddress checks the company address. Corporate
	// profiles only.
	VerificationKindCorporateAddress VerificationKind = "corporateAddress"
	// VerificationKindRegistrationNumber checks the company registration
	// number. Corporate profiles only.
	VerificationKindRegistrationNumber VerificationKind = "registrationNumber"
	// VerificationKindDateOfRegistration checks the company registration
	// date. Corporate profiles only.
	VerificationKindDateOfRegistration VerificationKind = "dateOfRegistration"
	// VerificationKindBeneficialOwnership checks the company's beneficial
	// owners. Corporate profiles only.
	VerificationKindBeneficialOwnership VerificationKind = "beneficialOwnership"
	// VerificationKindPowerOfAttorney checks that the representatives may act
	// for the company. Corporate profiles only.
	VerificationKindPowerOfAttorney VerificationKind = "powerOfAttorney"
)

// DocumentKind is what a [VerificationDocument] is. The set is open: the
// SDK sends any value as given, and kinds Monerium adds later work without
// an SDK update. The constants reflect the values observed on 2026-12-12.
type DocumentKind string

const (
	// DocumentKindPassport is a passport.
	DocumentKindPassport DocumentKind = "passport"
	// DocumentKindNationalIdentityCard is a national identity card.
	DocumentKindNationalIdentityCard DocumentKind = "nationalIdentityCard"
	// DocumentKindDrivingLicense is a driving license.
	DocumentKindDrivingLicense DocumentKind = "drivingLicense"
	// DocumentKindResidencePermit is a residence permit.
	DocumentKindResidencePermit DocumentKind = "residencePermit"
	// DocumentKindProofOfResidency proves an address, such as a utility bill.
	DocumentKindProofOfResidency DocumentKind = "proofOfResidency"
	// DocumentKindSourceOfFunds shows where the funds come from.
	DocumentKindSourceOfFunds DocumentKind = "sourceOfFunds"
	// DocumentKindCompanyFilePDF is a company document as a PDF.
	DocumentKindCompanyFilePDF DocumentKind = "companyFilePDF"
	// DocumentKindOther is any other document.
	DocumentKindOther DocumentKind = "other"
)

// DocumentSide is the side of a document a [VerificationDocument] shows.
// The set is open: the SDK sends any value as given. The constants reflect
// the values observed on 2026-12-12.
type DocumentSide string

const (
	// DocumentSideFront is the front of the document.
	DocumentSideFront DocumentSide = "front"
	// DocumentSideBack is the back of the document.
	DocumentSideBack DocumentSide = "back"
)

// ProfileReasonCode is why a profile is in its state, for example why it
// was closed. The set is open: codes Monerium adds later decode unchanged,
// so keep a default branch when switching on a ProfileReasonCode. The
// constants reflect the values observed on 2026-12-12.
type ProfileReasonCode string

const (
	// ProfileReasonCodeCompliance means a compliance decision.
	ProfileReasonCodeCompliance ProfileReasonCode = "compliance"
	// ProfileReasonCodeInactive means the profile was inactive.
	ProfileReasonCodeInactive ProfileReasonCode = "inactive"
	// ProfileReasonCodeUserRequested means the user asked for it.
	ProfileReasonCodeUserRequested ProfileReasonCode = "user-requested"
	// ProfileReasonCodeDuplicate means the profile duplicates another one.
	ProfileReasonCodeDuplicate ProfileReasonCode = "duplicate"
	// ProfileReasonCodeOther means any other reason.
	ProfileReasonCodeOther ProfileReasonCode = "other"
)

// Profile is a Monerium profile: the person or company that owns addresses,
// IBANs and orders, with its onboarding progress.
//
// Personal and corporate profiles share this one type. Kind tells them
// apart: switch on it with cases for [ProfileKindPersonal] and
// [ProfileKindCorporate], plus a default branch for kinds Monerium adds
// later.
type Profile struct {
	// ID is the profile ID.
	ID string `json:"id"`
	// Kind is whether the profile is personal or corporate.
	Kind ProfileKind `json:"kind"`
	// Name is the name of the person or company the profile belongs to.
	Name string `json:"name"`
	// State is the profile's onboarding state.
	State ProfileState `json:"state"`
	// Details is the state of the profile's details section.
	Details ProfileSection `json:"details"`
	// Form is the state of the profile's onboarding form.
	Form ProfileSection `json:"form"`
	// Verifications are the checks Monerium runs on the profile. Their kinds
	// depend on Kind.
	Verifications []ProfileVerification `json:"verifications"`
	// Meta explains the profile's state, for example why it was closed.
	Meta ProfileMeta `json:"meta"`
}

// ProfileSection is the state of one section of a [Profile].
type ProfileSection struct {
	// State is the section's state.
	State SectionState `json:"state"`
}

// ProfileVerification is one check Monerium runs on a [Profile].
type ProfileVerification struct {
	// Kind is what the verification checks.
	Kind VerificationKind `json:"kind"`
	// State is the verification's state.
	State VerificationState `json:"state"`
}

// ProfileMeta explains a profile's state. Both fields are empty when
// Monerium gives no reason.
type ProfileMeta struct {
	// Reason is a human-readable explanation.
	Reason string `json:"reason"`
	// ReasonCode is the machine-readable reason.
	ReasonCode ProfileReasonCode `json:"reasonCode"`
}
