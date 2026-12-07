extends GdUnitTestSuite
## F068 T040 (WORLD_DESIGN §4.1, F068-1): entering the Main Hub loads ONE aggregate mastery level of the student's school ×
## grade (`getMySchoolGradeMastery`) and shows it on the Spark Tree through `SparkTree.show_mastery()`; not enough data,
## an unknown level or a failure keep the default stage 3. GradeMasteryService only maps the contract body (no rule, R1).
## The zone wiring runs with a fake service; the service runs on FakeHttp (AuthHarness) with the contract fixture.

const ZONE: String = "res://scenes/world/zones/main_hub/Zone.tscn"
const ROUTE: String = "GET /learning/mastery/school-grade"


## TEST-ONLY (R17): a GradeMasteryService answering scripted levels without a network call.
class FakeGradeMastery:
	extends GradeMasteryService
	var answer: PackedStringArray = PackedStringArray()
	var calls: int = 0

	func load_levels() -> PackedStringArray:
		calls += 1
		await Engine.get_main_loop().process_frame
		levels = answer
		levels_loaded.emit(levels)
		return levels


func _hub_tree(runner: GdUnitSceneRunner) -> SparkTree:
	return runner.scene().get_node("Static/SparkTree") as SparkTree


func test_entering_the_hub_shows_the_grade_level_on_the_tree() -> void:
	var runner: GdUnitSceneRunner = scene_runner(ZONE)
	await runner.simulate_frames(1)
	var zone: ZoneRoot = runner.scene() as ZoneRoot
	var tree: SparkTree = _hub_tree(runner)
	assert_int(tree.stage).is_equal(SparkTreeModel.DEFAULT_STAGE)
	var fake: FakeGradeMastery = FakeGradeMastery.new()
	fake.answer = PackedStringArray(["mastered"])
	await zone.refresh_spark_tree(fake)
	assert_int(fake.calls).is_equal(1)
	assert_int(tree.stage).is_equal(4)
	fake.answer = PackedStringArray(["beginning"])
	await zone.refresh_spark_tree(fake)
	assert_int(tree.stage).is_equal(1)


func test_no_data_keeps_the_default_stage_3() -> void:
	var runner: GdUnitSceneRunner = scene_runner(ZONE)
	await runner.simulate_frames(1)
	var zone: ZoneRoot = runner.scene() as ZoneRoot
	var tree: SparkTree = _hub_tree(runner)
	tree.set_stage(0)
	var fake: FakeGradeMastery = FakeGradeMastery.new()
	await zone.refresh_spark_tree(fake)
	assert_int(tree.stage).is_equal(SparkTreeModel.DEFAULT_STAGE)
	assert_int(SparkTreeModel.DEFAULT_STAGE).is_equal(3)


func test_a_zone_without_tree_asks_nothing() -> void:
	var zone: ZoneRoot = auto_free(ZoneRoot.new()) as ZoneRoot
	var fake: FakeGradeMastery = FakeGradeMastery.new()
	await zone.refresh_spark_tree(fake)
	assert_int(fake.calls).is_equal(0)


func test_body_maps_to_levels() -> void:
	var sample: Dictionary = AuthHarness.fixture("SchoolGradeMastery")
	assert_array(Array(GradeMasteryService.levels_of(sample))).contains_exactly([String(sample["level"])])
	assert_array(Array(GradeMasteryService.levels_of({"status": "insufficient_data", "level": null}))).is_empty()
	assert_array(Array(GradeMasteryService.levels_of({"status": "available", "level": "legendary"}))).is_empty()
	assert_array(Array(GradeMasteryService.levels_of({"status": "available", "level": null}))).is_empty()
	assert_array(Array(GradeMasteryService.levels_of({}))).is_empty()


func test_service_reads_the_session_tenant_route() -> void:
	var h: AuthHarness = AuthHarness.create()
	await h.sign_in()
	var service: GradeMasteryService = GradeMasteryService.new(h.api)
	h.http.reply(ROUTE, 200, {"status": "available", "level": "developing"})
	var levels: PackedStringArray = await service.load_levels()
	assert_array(Array(levels)).contains_exactly(["developing"])
	var rec: FakeHttp.Recorded = h.http.last(ROUTE)
	assert_str(String(rec.headers.get("x-tenant-id", ""))).is_equal(AuthHarness.TENANT_ID)
	assert_str(rec.query).is_empty()
	h.http.reply(ROUTE, 200, {"status": "insufficient_data", "level": null})
	assert_array(Array(await service.load_levels())).is_empty()
	h.http.reply(ROUTE, 404, AuthHarness.problem(404, "NOT_FOUND"))
	assert_array(Array(await service.load_levels())).is_empty()
	var denied: Array[String] = []
	service.access_denied.connect(func(code: String) -> void: denied.append(code))
	h.http.reply(ROUTE, 403, AuthHarness.problem(403, "GAME_ACCESS_STUDENT_ONLY"))
	assert_array(Array(await service.load_levels())).is_empty()
	assert_array(denied).contains_exactly(["GAME_ACCESS_STUDENT_ONLY"])
	h.dispose()
