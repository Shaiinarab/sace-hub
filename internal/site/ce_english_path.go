package site

// Register CE English as an independent learning pathway. Its curriculum and
// deployment remain in the dedicated ce-english repository.
func init() {
	Paths = append(Paths, Path{
		Code: "ENG",
		Slug: "ce-english",
		Category: "LANGUAGE & PROFESSIONAL SKILLS",
		Title: "CE English · انگلیسی تخصصی مهندسی کامپیوتر",
		Description: "مسیر خودآموز ۸ هفته‌ای برای خواندن مستندات، فهم خطاها، GitHub، ارتباط تیمی، رزومه و مصاحبه فنی؛ با تمرین روزانه و پیگیری پیشرفت.",
		Level: "پایه تا متوسط",
		Status: "پروژه مستقل",
		Source: "CE English",
		Href: "https://shaiinarab.github.io/ce-english/",
		External: true,
	})
}
