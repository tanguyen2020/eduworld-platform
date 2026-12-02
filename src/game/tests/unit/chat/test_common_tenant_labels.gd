extends GdUnitTestSuite
## F141-AC-18, F141-AC-19 (T018; MULTITENANCY §8.3, FR-ORG-019, AGENTS R16): a student of the tenant `common` is never
## shown a "Trường" — the world chat tab reads "Cộng đồng" / "Community" (`ui.chat.hub.tab.community`, same accessible
## name) instead of "Cả trường", other tenants keep `ui.chat.hub.tab.world`; the virtual school ("EduWorld chung") never
## shows its name after login (`is_common_tenant = true` or `school.is_virtual = true`).

const PRE_LOGIN_SOURCES: PackedStringArray = [
	"res://scenes/auth/tenant_choice.gd", "res://scripts/core/models/api_problem.gd",
	"res://scripts/core/tenant_wording.gd",
]


class AppStateStub:
	extends Node
	var player: Dictionary = {}
	var feature_flags: Dictionary = {}
	var school_policies: Dictionary = {}
	var blocking_activity: StringName = &""


var store: ChatStore = null
var _locale: String = ""


func before_test() -> void:
	store = ChatStore.new()
	_locale = TranslationServer.get_locale()


func after_test() -> void:
	TranslationServer.set_locale(_locale)


func _listed() -> Array[ChatChannelModel]:
	var out: Array[ChatChannelModel] = []
	for raw: Variant in F112Fixtures.channels()["data"] as Array:
		var c: ChatChannelModel = ChatChannelModel.from_dict(raw)
		if c != null:
			out.append(c)
			store.ensure_channel(c)
	return out


func test_world_tab_reads_community_for_the_common_tenant() -> void:
	var state: ChatHubState = ChatHubState.new()
	state.common_tenant = true
	state.rebuild(_listed(), store, [] as Array[Dictionary], [] as Array[Dictionary], true)
	var world: PersistentChannelTab = state.tab("world")
	assert_object(world).is_not_null()
	assert_str(world.title_key).is_equal("ui.chat.hub.tab.community")
	TranslationServer.set_locale("vi")
	assert_str(tr(world.title_key)).is_equal("Cộng đồng")
	TranslationServer.set_locale("en")
	assert_str(tr(world.title_key)).is_equal("Community")


func test_world_tab_keeps_whole_school_for_other_tenants() -> void:
	var state: ChatHubState = ChatHubState.new()
	state.rebuild(_listed(), store, [] as Array[Dictionary], [] as Array[Dictionary], true)
	assert_str(state.tab("world").title_key).is_equal("ui.chat.hub.tab.world")
	TranslationServer.set_locale("vi")
	assert_str(tr("ui.chat.hub.tab.world")).is_equal("Cả trường")


func test_hub_service_follows_is_common_tenant_of_the_bootstrap() -> void:
	var app: AppStateStub = AppStateStub.new()
	var hub: ChatHubService = ChatHubService.new(null, null, null, null, app)
	app.player = {"is_common_tenant": true, "school": {"is_virtual": true}}
	hub.rebuild()
	assert_bool(hub.state.common_tenant).is_true()
	app.player = {"is_common_tenant": false, "school": {"is_virtual": false}}
	hub.rebuild()
	assert_bool(hub.state.common_tenant).is_false()
	app.free()


func test_virtual_school_name_is_never_shown() -> void:
	var b: Dictionary = AuthHarness.bootstrap()
	(b["school"] as Dictionary)["name"] = {"vi": "TH Demo A", "en": "Demo Primary A"}
	assert_bool(TenantWording.is_common(b)).is_false()
	assert_str(TenantWording.school_name(b, "vi")).is_equal("TH Demo A")
	var common: Dictionary = b.duplicate(true)
	common["is_common_tenant"] = true
	(common["school"] as Dictionary)["is_virtual"] = true
	(common["school"] as Dictionary)["name"] = {"vi": "EduWorld chung", "en": "EduWorld Common"}
	assert_bool(TenantWording.is_common(common)).is_true()
	assert_str(TenantWording.school_name(common, "vi")).is_empty()
	assert_str(TenantWording.school_name(common, "en")).is_empty()
	# A virtual school alone (flag missing on an old bootstrap) is hidden too.
	var virtual_only: Dictionary = b.duplicate(true)
	(virtual_only["school"] as Dictionary)["is_virtual"] = true
	assert_str(TenantWording.school_name(virtual_only, "vi")).is_empty()
	assert_str(TenantWording.school_name({}, "vi")).is_empty()


func test_no_post_login_screen_reads_the_school_name_directly() -> void:
	# Every school / tenant name after login goes through TenantWording.school_name (F141-AC-19, R16).
	var re: RegEx = RegEx.create_from_string("tenant_name|school_name|\\[\"school\"\\]|get\\(\"school\"")
	var offenders: PackedStringArray = []
	for root: String in ["res://scenes", "res://scripts"]:
		for path: String in _gd_files(root):
			if path in PRE_LOGIN_SOURCES:
				continue
			for line: String in FileAccess.get_file_as_string(path).split("\n"):
				if not line.strip_edges().begins_with("#") and re.search(line) != null:
					offenders.append("%s: %s" % [path, line.strip_edges()])
	assert_array(Array(offenders)).is_empty()


static func _gd_files(dir: String) -> PackedStringArray:
	var out: PackedStringArray = []
	for f: String in DirAccess.get_files_at(dir):
		if f.ends_with(".gd"):
			out.append(dir.path_join(f))
	for d: String in DirAccess.get_directories_at(dir):
		out.append_array(_gd_files(dir.path_join(d)))
	return out
