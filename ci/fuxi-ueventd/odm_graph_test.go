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
		android.PrepareForTestWithArchMutator,
		android.PrepareForTestWithVisibility,
		android.PrepareForTestWithFilegroup,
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
			want := []string{"ueventd-odm.rc"}
			config := fixtures
			if device == "fuxi" {
				module := strings.TrimSpace(string(read("fuxi-fragment-module.txt")))
				config = config.Extend(android.FixtureModifyProductVariables(func(vars android.FixtureProductVariables) {
					vars.VendorVars = map[string]map[string]string{
						"xiaomi_sm8550": {"odm_ueventd_fragment": module},
					}
				}))
				want = append(want, "ueventd.fuxi.rc")
			}
			result := config.RunTest(t)
			generator := result.ModuleForTests(t, "sm8550_odm_ueventd_config", "").Rule("generator")
			var names []string
			for _, input := range generator.Implicits {
				if strings.HasSuffix(input.Base(), ".rc") {
					names = append(names, input.Base())
				}
			}
			android.AssertDeepEquals(t, "ordered ODM configuration inputs", want, names)

			variants := result.ModuleVariantsForTests("ueventd-odm.rc")
			if len(variants) != 1 {
				t.Fatalf("expected one ODM install module variant, got %v", variants)
			}
			installer := result.ModuleForTests(t, "ueventd-odm.rc", variants[0]).Module().(*PrebuiltEtc)
			android.AssertPathRelativeToTopEquals(t, "ODM install directory", "out/target/product/test_device/odm/etc", installer.installDirPaths[0])
			android.AssertStringEquals(t, "ODM filename", "ueventd.rc", installer.outputFilePaths[0].Base())
		})
	}
}
