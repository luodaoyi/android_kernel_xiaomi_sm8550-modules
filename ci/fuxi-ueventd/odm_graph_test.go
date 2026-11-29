package etc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"android/soong/android"
	"android/soong/genrule"
)

func TestFuxiOdmUeventdGraph(t *testing.T) {
	const common = "device/xiaomi/sm8550-common/"
	const fuxi = "device/xiaomi/fuxi/"
	read := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join(os.Getenv("FUXI_FIXTURE"), name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	fixtures := android.GroupFixturePreparers(
		android.PrepareForIntegrationTestWithAndroid,
		android.PrepareForTestWithNamespace,
		android.FixtureModifyConfig(android.SetKatiEnabledForTests),
		android.FixtureModifyProductVariables(func(vars android.FixtureProductVariables) {
			vars.NamespacesToExport = []string{strings.TrimSuffix(common, "/"), strings.TrimSuffix(fuxi, "/")}
		}),
		PrepareForTestWithPrebuiltEtc,
		genrule.PrepareForTestWithGenRuleBuildComponents,
		android.FixtureMergeMockFs(android.MockFS{
			"Android.bp":                   nil,
			common + "Android.bp":          []byte("soong_namespace {}"),
			common + "init/Android.bp":     read("common.bp"),
			common + "init/ueventd-odm.rc": nil,
			fuxi + "Android.bp":            read("fuxi.bp"),
			fuxi + "init/ueventd.fuxi.rc":  read("ueventd.fuxi.rc"),
		}),
	)
	for _, device := range []string{"default", "fuxi"} {
		t.Run(device, func(t *testing.T) {
			config := fixtures
			if device == "fuxi" {
				module := strings.TrimSpace(string(read("fuxi-fragment-module.txt")))
				config = android.GroupFixturePreparers(config, android.FixtureModifyProductVariables(func(vars android.FixtureProductVariables) {
					vars.VendorVars = map[string]map[string]string{
						"xiaomi_sm8550": {"odm_ueventd_fragment": module},
					}
				}))
			}
			result := config.RunTest(t)
			generator := result.ModuleForTests(t, "sm8550_odm_ueventd_config", "")
			manifest := android.RuleBuilderSboxProtoForTests(t, result.TestContext, generator.Output("genrule.sbox.textproto"))
			command := manifest.Commands[0].GetCommand()
			stock := strings.Index(command, "ueventd-odm.rc")
			fragment := strings.Index(command, "ueventd.fuxi.rc")
			if stock < 0 || (device == "fuxi" && fragment <= stock) || (device == "default" && fragment >= 0) {
				t.Fatalf("unexpected ODM generation command: %s", command)
			}

			variants := result.ModuleVariantsForTests("ueventd-odm.rc")
			if len(variants) != 1 {
				t.Fatalf("expected one ODM install module variant, got %v", variants)
			}
			installer := result.ModuleForTests(t, "ueventd-odm.rc", variants[0]).Module().(*PrebuiltEtc)
			android.AssertPathRelativeToTopEquals(t, "ODM install directory", "out/target/product/test_device/odm/etc", installer.installDirPaths[0])
			android.AssertStringEquals(t, "ODM filename", "ueventd.rc", installer.outputFilePaths[0].Base())
			installs := android.GetInstallFiles(result.TestContext.OtherModuleProviderAdaptor(), installer).KatiInstalls
			if len(installs) != 1 || !strings.HasSuffix(installs.BuiltInstalled(), "/odm/etc/ueventd.rc") {
				t.Fatalf("expected one Kati install rule for /odm/etc/ueventd.rc, got %q", installs.BuiltInstalled())
			}
		})
	}
}
