// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/country"
)

// LocalLaw is a request template written for one country's own data-protection
// law. Its complaint letter is complaint.<ID>.tmpl when Authority is set.
type LocalLaw struct {
	ID, Country string
	Lang        string // language of the letter; "" for English
	Name        string // how the law is named to the user
	Authority   string // complaint addressee; "" when no complaint letter exists
	Subject     string
	Basis       string // citation and deadline for evidence reports
}

// LocalLaws is the one table behind BuiltinTemplates, LocalLawTemplate, the
// letter subjects, the complaint authorities and the evidence citations.
var LocalLaws = []LocalLaw{
	{"lgpd", "BR", "pt", "LGPD", "Agência Nacional de Proteção de Dados (ANPD)", "Solicitação de eliminação de dados pessoais - LGPD art. 18", "Brazil LGPD (Lei 13.709/2018), art. 18. The law sets no deadline for erasure; a response within 15 days was requested."},
	{"lfpdppp", "MX", "es", "LFPDPPP", "Secretaría Anticorrupción y Buen Gobierno (SABG)", "Solicitud de cancelación de datos personales (derechos ARCO) - LFPDPPP", "Mexico LFPDPPP, ARCO rights (cancelación, arts. 24 and 26). The controller must respond within 20 business days (art. 31)."},
	{"lpdp", "AR", "es", "Ley 25.326", "Agencia de Acceso a la Información Pública (AAIP)", "Solicitud de supresión de datos personales - Ley 25.326 art. 16", "Argentina Ley 25.326, art. 16 (supresión). A response within 30 days was requested."},
	{"popia", "ZA", "", "POPIA", "Information Regulator (South Africa)", "Request for deletion of personal information - POPIA section 24 and objection under section 11(3)", "South Africa POPIA, section 24 and section 11(3). A response within 30 days was requested; the Act sets no fixed deadline."},
	{"ukgdpr", "GB", "", "UK GDPR", "", "UK GDPR Data Erasure Request - Article 17 Right to Erasure", "UK GDPR Article 17 (Right to Erasure). The controller must respond within one month of the latest of receipt, receipt of identity information it requested under Article 12(6), or payment of any fee, extendable by two months with notice (Articles 12(3) and 12A)."},
	{"appi", "JP", "ja", "APPI", "個人情報保護委員会", "保有個人データの利用停止等及び第三者提供の停止の請求（個人情報保護法第35条）", "Japan APPI (Act on the Protection of Personal Information), art. 35 (cessation of use or erasure). The Act sets no fixed deadline (\"without delay\"); a response within 30 days was requested."},
	{"pipa", "KR", "ko", "PIPA", "개인정보 보호위원회", "개인정보 처리정지·삭제 요구 - 개인정보 보호법 제36조·제37조", "South Korea PIPA (Personal Information Protection Act), arts. 36 and 37 (deletion; suspension of processing and withdrawal of consent). The Enforcement Decree (arts. 43(3), 44(2)) sets 10 days to act and notify; a response within 30 days was requested."},
	{"kvkk", "TR", "tr", "KVKK", "Kişisel Verileri Koruma Kurulu", "Kişisel verilerin silinmesi talebi - KVKK m. 7 ve m. 11", "Turkey KVKK (Law No. 6698), arts. 7 and 11(1)(e),(f). The controller must conclude the request within thirty days, free of charge (art. 13(2))."},
	{"fz152", "RU", "ru", "152-FZ", "Федеральная служба по надзору в сфере связи, информационных технологий и массовых коммуникаций (Роскомнадзор)", "Требование о прекращении обработки и уничтожении персональных данных - статьи 14, 20 и 21 Федерального закона № 152-ФЗ", "Russia Federal Law No. 152-FZ \"On Personal Data\", arts. 14, 15, 20 and 21 (destruction). The operator must cease unlawful processing within 3 working days and destroy within 10 working days (art. 21(3)); within 30 days after consent is withdrawn (art. 21(5)). The letter asks for a reply within 10 working days (art. 20) and action within these statutory periods."},
	{"pipl", "CN", "zh", "PIPL", "国家互联网信息办公室", "删除个人信息的请求 - 个人信息保护法第四十七条", "China PIPL (Personal Information Protection Law), arts. 15 and 47 (deletion). The Law sets no fixed deadline (art. 50 requires a convenient mechanism and reasons for refusal); a response within 30 days was requested."},
	{"uupdp", "ID", "id", "UU PDP", "", "Permintaan penghapusan Data Pribadi - Pasal 8, Pasal 43, dan Pasal 44 UU PDP", "Indonesia UU PDP (Law No. 27 of 2022), arts. 8, 9, 40(1)-(2), 43 and 44 (end processing, delete, destroy). Art. 40(2) requires processing to stop within 3 x 24 hours of a consent withdrawal; the Law sets no deadline for deletion, so a response within 30 days was requested."},
	{"pdplvn", "VN", "vi", "Luật BVDLCN", "Bộ Công an (cơ quan chuyên trách bảo vệ dữ liệu cá nhân)", "Yêu cầu xóa dữ liệu cá nhân - Điều 4 và Điều 14 Luật Bảo vệ dữ liệu cá nhân", "Vietnam Luật BVDLCN (Law on Personal Data Protection, No. 91/2025/QH15, in force 1 Jan 2026), arts. 4(1)(d), 14(1)(a), 14(3), 14(5). The Law sets no number of days in its own text; Decree 356/2025/ND-CP art. 5(4) sets 2 working days to respond and 20 days to act (30 if processors or third parties must delete), and the letter asks for those periods."},
	{"pdplsa", "SA", "ar", "PDPL (SA)", "الهيئة السعودية للبيانات والذكاء الاصطناعي (سدايا)", "طلب إتلاف البيانات الشخصية - المادة 4 من نظام حماية البيانات الشخصية", "Saudi Arabia Personal Data Protection Law (Royal Decree M/19, amended by M/148), arts. 2, 4, 5(2), 18, and Implementing Regulations arts. 3(1)(a) and 8 (PDPL). Destruction on the data subject's request; the Regulations require action within 30 days, extendable by 30 with prior notice."},
	{"pdpatw", "TW", "zh-Hant", "個資法 (TW)", "", "刪除個人資料之請求 - 個人資料保護法第11條", "Taiwan Personal Data Protection Act (PDPA), arts. 11(3),(4), 13(2), 51(2). The controller must decide within 30 days, extendable by 30 with written reasons."},
	{"pdpams", "MY", "ms", "PDPA 2010 (MY)", "Pesuruhjaya Perlindungan Data Peribadi, Jabatan Perlindungan Data Peribadi (JPDP), Malaysia", "Notis penarikan balik persetujuan dan pemberhentian pemasaran langsung - seksyen 38 dan 43 Akta Perlindungan Data Peribadi 2010", "Malaysia Personal Data Protection Act 2010 (Act 709), s. 38(1),(2): written withdrawal of consent; the controller must cease processing; s. 43(1): notice to stop processing for direct marketing. The Act has no erasure right and no deadline; a response within 30 days was requested."},
	{"pdplae", "AE", "ar", "PDPL (AE)", "مكتب الإمارات للبيانات، أو الجهة التي آلت إليها اختصاصاته", "طلب محو البيانات الشخصية - المادة 15 من المرسوم بقانون اتحادي رقم 45 لسنة 2021", "UAE Federal Decree-Law No. 45 of 2021 (PDPL), arts. 2(1)(c), 15(2), 15(3), 17(1), 19, 24. Erasure when data is no longer necessary, consent is withdrawn or the subject objects; no deadline in the Decree-Law, a response within 30 days was requested."},
	{"pdpleg", "EG", "ar", "Law 151/2020 (EG)", "مركز حماية البيانات الشخصية - جمهورية مصر العربية", "طلب محو البيانات الشخصية - المادة 2 من قانون حماية البيانات الشخصية (القانون رقم 151 لسنة 2020)", "Egypt Law No. 151 of 2020 (Personal Data Protection Law 151/2020), art. 2(2)-(3) (withdrawal of consent, erasure); art. 32 requires a reply within six working days. A reply within six working days was requested."},
	{"pdpasg", "SG", "", "PDPA 2012 (SG)", "", "Notice of withdrawal of consent - section 16 Personal Data Protection Act 2012", "Singapore PDPA 2012 (Personal Data Protection Act 2012), s. 16(1),(4): withdrawal of consent; the organisation must cease collecting, using and disclosing. s. 25 retention limitation. The Act has no erasure right and no deadline; a response within 30 days was requested."},
	{"pdpohk", "HK", "", "PDPO (HK)", "", "Direct marketing opt-out, erasure of data no longer required and data access request - Personal Data (Privacy) Ordinance (Cap. 486), sections 35G, 26 and 18", "Hong Kong Personal Data (Privacy) Ordinance (Cap. 486), ss. 35G, 35L (stop direct marketing and third-party provision), s. 26 and DPP 2(2) (erasure of data no longer required), ss. 18-19 (data access request). The Ordinance has no general right to erasure; s. 19(1) gives 40 days for the access request and ss. 35G and 35L set no deadline."},
	{"privacyau", "AU", "", "Privacy Act (AU)", "Office of the Australian Information Commissioner (OAIC)", "Direct marketing opt-out, access request and destruction of information no longer needed - Privacy Act 1988 (Cth), APPs 7, 11 and 12", "Australia Privacy Act 1988 (Cth), Australian Privacy Principles (APPs) 7.6-7.7 (stop direct marketing, name the source), 12 (access), 3.3, 6.1 and 8.2 (withdrawal of consent) and 11.2 (destroy or de-identify information no longer needed). The Act has no general right to erasure. It requires an organisation to act on the direct marketing, source and access requests within a reasonable period and sets no number of days; OAIC guidance treats 30 days as a reasonable period in most cases, and a response within 30 days was requested."},
}

// LookupLaw returns the local-law entry for a template id.
func LookupLaw(id string) (LocalLaw, bool) {
	for _, l := range LocalLaws {
		if l.ID == id {
			return l, true
		}
	}
	return LocalLaw{}, false
}

// LocalLawTemplate is the template written for country's own law ("" if none).
// country is an ISO code or an English name.
func LocalLawTemplate(c string) string {
	code, ok := country.Code(c)
	if !ok {
		return ""
	}
	for _, l := range LocalLaws {
		if l.Country == code {
			return l.ID
		}
	}
	return ""
}

// AIProviderCategory is the broker category gated by options.ai_providers.
const AIProviderCategory = broker.AIProviderCategory

// DefaultGate is the categories to skip by default: ai-provider unless the user
// opted in (options.ai_providers), b2b likewise (options.b2b), and device-id-only. Asking for a category or
// naming brokers by ID lifts it. c may be nil (no config yet): the gate then applies.
func (c *Config) DefaultGate(categories, ids []string) []string {
	if len(ids) > 0 {
		return nil
	}
	asked := broker.Set(categories)
	var gate []string
	if (c == nil || !c.Options.AIProviders) && !asked[AIProviderCategory] {
		gate = append(gate, AIProviderCategory)
	}
	if (c == nil || !c.Options.B2B) && !asked[broker.B2BCategory] {
		gate = append(gate, broker.B2BCategory)
	}
	if !asked[broker.DeviceIDCategory] {
		gate = append(gate, broker.DeviceIDCategory)
	}
	return gate
}

// SkippedCategories is options.excluded_categories plus DefaultGate: what
// every default broker list leaves out.
// c may be nil, as for DefaultGate.
func (c *Config) SkippedCategories(categories, ids []string) []string {
	if c == nil {
		return c.DefaultGate(categories, ids)
	}
	return append(append([]string{}, c.Options.ExcludedCategories...), c.DefaultGate(categories, ids)...)
}

// RequestTemplate is the template to send for a profile in country: the
// configured one, except that the default gdpr becomes the country's own law
// template unless NoLocalLaw is set.
func (c *Config) RequestTemplate(country string) string {
	t := c.Options.Template
	if t == "" || t == "gdpr" {
		if l := LocalLawTemplate(country); l != "" && !c.Options.NoLocalLaw {
			return l
		}
		return "gdpr"
	}
	return t
}
