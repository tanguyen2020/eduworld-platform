class_name RegistrationTermsModel
extends RefCounted
## `RegistrationTerms` of `getRegistrationTerms` (F135-AC-01, AC-10, AC-15; specs/openapi): the self-registration switch,
## the parent-step terms (plain text with an immutable version, in the requested language) and the field lengths.
## Absent, invalid or failed → `enabled = false` (S01 hides "Tạo tài khoản"; signing in still works).

const TEXT_MAX: int = 8000
const VERSION_MAX: int = 32

var enabled: bool = false
var terms_version: String = ""
var locale: String = ""
var text: String = ""
var max_username: int = 32
var max_password: int = 128
var max_email: int = 254


static func from_dict(data: Variant) -> RegistrationTermsModel:
	var t: RegistrationTermsModel = RegistrationTermsModel.new()
	if not data is Dictionary:
		return t
	var d: Dictionary = data as Dictionary
	var version: String = DataRead.str_of(d, "terms_version")
	var body: String = DataRead.str_of(d, "text")
	if version.is_empty() or version.length() > VERSION_MAX or body.is_empty() or body.length() > TEXT_MAX:
		return t
	t.enabled = DataRead.bool_of(d, "enabled")
	t.terms_version = version
	t.locale = DataRead.str_of(d, "locale").left(8)
	t.text = body
	var lengths: Dictionary = DataRead.dict_of(d, "max_lengths")
	t.max_username = clampi(DataRead.int_of(lengths, "username", 32), 3, 32)
	t.max_password = clampi(DataRead.int_of(lengths, "password", 128), 8, 128)
	t.max_email = clampi(DataRead.int_of(lengths, "parent_email", 254), 6, 254)
	return t
