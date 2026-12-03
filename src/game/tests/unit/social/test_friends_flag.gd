extends GdUnitTestSuite
## F135 (F095-AC-23, CHILD_SAFETY §3.6): the bootstrap `PlayerBootstrap.feature_flags` is a flat map whose keys carry
## the dots (`"social.friends_enabled"`, like `"learning.school_assignments_in_game"`), never a nested
## `{"social": {"friends_enabled": …}}`. SocialPolicyModel and ChatHubService read the flat key; only an explicit
## `false` hides the ways to add a friend and the "Nhắn tin" button — absent or not a bool = shown (spec F135
## clarification "vắng = hiện"). Display only, the server decides (AGENTS R1, R7).

const FLAG: String = "social.friends_enabled"

var _flags: Dictionary = {}
var _policies: Dictionary = {}


func before_test() -> void:
	_flags = AppState.feature_flags
	_policies = AppState.school_policies


func after_test() -> void:
	AppState.feature_flags = _flags
	AppState.school_policies = _policies


func test_the_contract_bootstrap_carries_the_flat_key_on() -> void:
	var flags: Dictionary = AuthHarness.bootstrap().get("feature_flags") as Dictionary
	assert_bool(flags.has(FLAG)).is_true()
	assert_bool(flags.has("social")).is_false()
	assert_bool(SocialPolicyModel.friends_enabled(flags)).is_true()


func test_only_an_explicit_flat_false_hides_friends() -> void:
	var flags: Dictionary = AuthHarness.bootstrap().get("feature_flags") as Dictionary
	flags[FLAG] = false
	assert_bool(SocialPolicyModel.friends_enabled(flags)).is_false()
	assert_bool(SocialPolicyModel.friends_enabled({FLAG: false})).is_false()
	assert_bool(SocialPolicyModel.friends_enabled({FLAG: true})).is_true()
	assert_bool(SocialPolicyModel.friends_enabled({})).is_true()
	assert_bool(SocialPolicyModel.friends_enabled({FLAG: "false"})).is_true()
	assert_bool(SocialPolicyModel.friends_enabled({FLAG: 0})).is_true()


func test_dm_policy_reads_the_flat_key() -> void:
	var hub: ChatHubService = ChatHubService.new(null, null, null, null, AppState)
	AppState.school_policies = {}
	AppState.feature_flags = {FLAG: false}
	assert_bool(hub.dm_policy_allows()).is_false()
	AppState.feature_flags = {FLAG: true}
	assert_bool(hub.dm_policy_allows()).is_true()
	AppState.feature_flags = {}
	assert_bool(hub.dm_policy_allows()).is_true()
