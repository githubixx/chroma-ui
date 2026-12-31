// SPDX-License-Identifier: GPL-3.0-or-later

package chromaui

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"testing"
)

func TestBundledThemeMetadataAndArtwork(t *testing.T) {
	fingerprints := map[string]string{
		"funny-raccoon-1/theme.yaml":                                     "fc6b3f29ccd7d57b5d2b22580dbf2fe4406886ac5a8860bd801864d23c5c1125",
		"funny-raccoon-1/assets/raccoon-selfie.webp":                     "39fcd727740445eea6cd1d4b0c3d07d283d57af394e45edfed29b16981982f96",
		"leather-style-black-1/theme.yaml":                               "46c6b45fdb6cc2c211e23d2623594b4c8cdfc17fe9c0c796449cdbf6f142c04e",
		"leather-style-black-1/assets/control-surface.webp":              "45eea860786f35219484831e5d01e29ee0965b15521d99cbfa98f9364b958dea",
		"leather-style-black-1/assets/editorial-desktop.webp":            "766dc4a73771d5b0a9116eed62f441b7a4ca5e23e67b49171f79eed9e90020d9",
		"leather-style-black-1/assets/editorial-mobile.webp":             "f8c55f49d0869f871c694913e5a5a4fa3298da7734ac5fb0b52379a9792fd3bb",
		"leather-style-black-1/assets/panel-frame.webp":                  "56ecedccc86b99b098b53bb1671c10beda9d0e768c680e759d22370cbaa1ffda",
		"leather-style-black-1/assets/panel-surface.webp":                "eefc05ff9874dd8caf0afb70b10e5817b78bc847380b5863957f81e6aeb1d923",
		"leather-style-red-1/theme.yaml":                                 "e2db339fcf9a83d3db29052800342c60770536cda54dbf2d1c603017bc461513",
		"leather-style-red-1/assets/control-surface.webp":                "75f850a18c3533114c90aa47bd3038755cbe7110dacf03471535023e6d06482e",
		"leather-style-red-1/assets/editorial-desktop.webp":              "965f32cfca0bc456d9e1be7fb88d6ca7e02ff51b39aa6866c31f23c78c9cbafe",
		"leather-style-red-1/assets/editorial-mobile.webp":               "2c7f1cbef0c4ac8b5820efff20a966870a748a6a85052e2e600ac4d9c5269b33",
		"leather-style-red-1/assets/panel-frame.webp":                    "f25fe9ba7e11c89ca0fb854f17f80a477b35580be3102fcc13348a0d33e9a543",
		"leather-style-red-1/assets/panel-surface.webp":                  "caa976f2e328543bca98b9aaa1ef04a7665c3810498728055b3041e0c78cf28d",
		"fitness/assets/noise.svg":                                       "90ec0b01e7bd68b7d92221148adbb6c75f883d0fb0dff620b85bc418ac9c48b7",
		"retro-arcade/assets/noise.svg":                                  "14ff350f15318219574f7d8d4f643c63679d158a81183f47737ace734049f6ae",
		"aurora-glass-1/assets/aurora-desktop.avif":                      "5fbae4d56cd01df73476f97a7263ef2754d0ca9c82ec302c0158c3e9d89978aa",
		"aurora-glass-1/assets/aurora-desktop.webp":                      "bf621f3920581952724d49a346924d76e44331bd8eaa10bad8e6eb2a45edeaff",
		"aurora-glass-1/assets/aurora-mobile.avif":                       "ba78261962917cded64038708d13d09c31130cd851ebd92dcf2d99753e2532f2",
		"aurora-glass-1/assets/aurora-mobile.webp":                       "d466bab570e6c1e378751f7cde6f709c8892eb2f47886b1de5cf8a6b2b21b303",
		"aurora-glass-1/assets/panel-gloss.svg":                          "3acd9536bdb8e5e89ec22f4fa3b383d054ad36277392fb86ec5299f6dd9926a9",
		"aurora-glass-1/assets/button-glint.svg":                         "d16fb1f6a11962cb9ccdd1ff2560af65e616f89479ff5178f4e6bbcbe8cf3af5",
		"luxury-1/assets/gloss-panel.svg":                                "578c9dc5de214b7347f14c8853195a1c4cc77b850868a49eca5d606e35d12384",
		"luxury-1/assets/gloss-pill.svg":                                 "dcb33f99368c12646ee65a36fb0daffbbd749105a0b9aa8031ad84da192aedfb",
		"golden-moon/assets/bg.svg":                                      "662e23a452e70a95035546e47310e36e36e3bca2c3fc3aa96658f623f571d581",
		"solar-system-1/assets/ea479543-e6c8-4684-8f93-ee70ddcdb6fb.png": "ab88417da7b3e55355f962a94f0b415b3411ecab881cd5790f8b58ddfdcd8161",
		"space-night-1/assets/space-night-desktop.avif":                  "ce4aa2b74e4c877d20bb8adb7b99c95249071e0fe3f17740d7196b93cc73add6",
		"space-night-1/assets/space-night-desktop.webp":                  "0a68369d9bc3a45769a4ef1740e52a02e0188a7fa387486beb27ce5c3f540177",
		"space-night-1/assets/space-night-desktop.png":                   "3c6f66b68d9d0b8c5c867f6d39835d637b30d6c01dd9ec0a7e04b94abaf7de06",
		"space-night-1/assets/space-night-mobile.avif":                   "6f890e6bf32a378f6f417be654914959a28c3260aadfea2d8b1c5ac72001bdda",
		"space-night-1/assets/space-night-mobile.webp":                   "c3c37fe86f1c09bacf362ca73eef101ea6df327cb4fe1e1804cdb75c941d00c8",
		"space-night-1/assets/space-night-mobile.png":                    "6838ee15f4083026127ada89df84e3b9e9ec9552e8022b38f964d4113c6294a7",
		"aurora-glass-1/theme.yaml":                                      "730f2edcf3b1ffc9177446db5c25c14d2c25bfa78a96ddbee0d17954f2e93129",
		"fitness/theme.yaml":                                             "7f4b3a56e04396026cf9fd38c73b7a10a65446b742be0811a635f5d9c18a2d25",
		"glas-1/theme.yaml":                                              "107fc6dfb5d15a9fc27d24c40c1b6cb6f9d97666d9279a73e288ad04b99946c0",
		"glas-2/theme.yaml":                                              "26be07ad57624f10a7b43bff06450b44e909edabb408938525ed01cd6832875b",
		"glas-3/theme.yaml":                                              "2df44ebec66f2e44584800f2f1aee30c7bf7a1230e15b05179e04befdd5d0f77",
		"gold-1/theme.yaml":                                              "c94d84b496bff414f283b2ab90088f22532dcaabf870d48237fc0838495e9610",
		"golden-moon/theme.yaml":                                         "59be3ab5c2b10b9fa704eb2ec2d7b4da299d8eb1b3de87f6c936eaae6d640f19",
		"lighting-1/theme.yaml":                                          "41310919bdd2e09cc00b6fdea0d2d22dbcad3f8c2794def72c8a0fc4c36c92c2",
		"luxury-1/theme.yaml":                                            "9a3e3e847dfab43f1414e2aafe5e6cbd22bb8b1f7164cb04e13326389ed4a66a",
		"mantle-1/theme.yaml":                                            "bca1217c475612ae785637a0b0c735cd9bfe5a5ee882717ae483490b9b2bf242",
		"retro-arcade/theme.yaml":                                        "86cab315e531968a3e2f3c99a2fdb1835005e3a3db5a8f1eee6c58637741c887",
		"solar-system-1/theme.yaml":                                      "f4a04c9c78dc9783eb4f25b100e1ae786160798c79a8d8bcd08edeb8d2b9a73d",
		"space-night-1/theme.yaml":                                       "8bce3c52e5c6ce6bd6d301bb81498389f7e0307138b92c573e1b5f09c9ca09aa",
		"spaceship-blue-dark/theme.yaml":                                 "7c63a55d24de753ca00645342c8cff504198375382f3230538e1a0ebe535c8fc",
		"spaceship-blue-light/theme.yaml":                                "16e73dcd29ec31a2acd136821f98b0afa56a2c136ba06333cbd7d01cb9792dc1",
		"spaceship-cyan-dark/theme.yaml":                                 "d4be922bad8de7ed45ada4b6e7ef3974d67a106be5083ca26bb58349f35e9df3",
		"spaceship-cyan-light/theme.yaml":                                "c895b8d650a091052d68bd6baaf624049df42b50daa059592c935ac94db0973d",
		"spaceship-green-dark/theme.yaml":                                "1b0ae199928129d968807eab3b9a2d81e0f8bd3b2c1d9e03e8f4d71db6ca22db",
		"spaceship-green-light/theme.yaml":                               "148b6f195ba8b2adb3df5e99ab385ae1afae18cad1b723068ad7db0ac35165b6",
		"spaceship-magenta-dark/theme.yaml":                              "976833754e65785ff0c3a11d7a2e64b010c3c29c7f33f91dd003a9b12f35d913",
		"spaceship-magenta-light/theme.yaml":                             "70c2f0b90ed065378c907dcd10d5520d351a24225af199699881c301f7ec6a1c",
		"spaceship-mono-dark/theme.yaml":                                 "313a0070226bc6c30b5fd9628fad0ef90e3fb6384efc0f00bd537af62e96612b",
		"spaceship-mono-light/theme.yaml":                                "cd0f2b73bcbb7df67596d169821ba7f702f473d6c816ec20d44faa41bf43bf86",
		"spaceship-orange-dark/theme.yaml":                               "b768466f3bc64be4b3b4393ffd66018f8d14736dcef673b68a004becf2925c9a",
		"spaceship-orange-light/theme.yaml":                              "191ae72280dcfee125ca27afd8545b69978bbba36e705c46e5637d0064bd5581",
		"spaceship-purple-dark/theme.yaml":                               "a13ebc8e6c6d77e4f8d894215ee1437f9ba4b6ddd63fdeefbb2c9778ce0fc949",
		"spaceship-purple-light/theme.yaml":                              "f1d0eda00270cec1010e7dc5d174ffc9a4acb81dffa67c201542b74a3853d013",
		"spaceship-red-dark/theme.yaml":                                  "98b8d15c9b5a158a174de200758e007541200c570b411dcbfd2f4da540a20359",
		"spaceship-red-light/theme.yaml":                                 "89a7afbd2ca97458df8c3cba7d9f8f32f3c475f945261ccd7b649c614f123227",
		"spaceship-yellow-dark/theme.yaml":                               "142426d053599a746d582dd8ee1a24da367397f8a24da4624b7214db899d7e39",
		"spaceship-yellow-light/theme.yaml":                              "72fa96a6ec0bc8f7ac2f1acf6c2a78690b9ff88f5ef9364bb8c49c2b43a15236",
		"light/theme.yaml":                                               "eb72378f544a273887c8cb4c842737498cf885e7046fc4962f73bb53c3aeeae7",
		"dark/theme.yaml":                                                "f432880de43c102077b1c5d0f5e72dc7933308d1bea3acb346650d050d7e7ac7",
		"cartoon-1/theme.yaml":                                           "77b52eafb4bbba6df9cb97cc74c8603b206caf136c3ace82b27ec710d1294879",
		"metal-1/theme.yaml":                                             "96e1231e7c7ec3a3c3d663883a933f3e3fd3406335196bbf57104f80010244f3",
		"spaceship-2/theme.yaml":                                         "293a632e6012555cfb50f1c58e928baf05210ca2ae5fc7d099c96e643f92d1da",
		"spaceship-grey-dark/theme.yaml":                                 "b1d4c9a1b0f3dab566c8e732374c1dae6c2f7810ab2b6b92a14f17eec6b44cf8",
		"spaceship-grey-light/theme.yaml":                                "a2f914eece9aed38bc43f0a25b660e2245663f5e8380632730b11579f721ce3f",
		"crt-starfield-1/theme.yaml":                                     "0b6fe1359ba65bbb9dc9508e34e910fe7ed69f1132c2cf16c11e4c3db5054e57",
		"crt-starfield-1/assets/crt-hero-fade.webp":                      "b3d7ee1dca230a4bf363df7f1b33e30c83540b4561678b9ac18c62176c5d2457",
		"crt-starfield-1/assets/crt-sky.webp":                            "43c597fa4c32fb28e1ae2ea6af853a3d8eccd0a0489786351c42d4bc3b9833b2",
		"golden-orbit-1/theme.yaml":                                      "c395d151b86dba00806d100292280d0543b6c4c6488fcac2da5d4ecccbaf6d23",
		"golden-orbit-1/assets/canvas-desktop.webp":                      "c9a84f36bd207ee285cb3bc1f72232e48260e61eacfda3c37e6acab48cbdefc9",
		"golden-orbit-1/assets/canvas-mobile.webp":                       "749c81cf5805be5b0c8c26dd35abd4d5bc928d00c5d1f1b0e27336aa94c86dd0",
		"golden-orbit-1/assets/control-primary.webp":                     "a21ad99510b365d6ab3be07dd86cf26b766deb92859a2f8adbe7a925ba17587f",
		"golden-orbit-1/assets/control-secondary.webp":                   "e818779926916e3492f99acd10e2f9a2f3eae1a4c1327b8e09d6dc4c0ec50a1a",
		"golden-orbit-1/assets/field-recess.webp":                        "bb2532ead41a4a518f8936ce65f57967cc7fe442187ff2d2c21603b27e87c435",
		"golden-orbit-1/assets/panel-frame.webp":                         "dcec1f0bdc28c4447f7f79c9968c76b398a109a3cd474fe5f536875260469d43",
		"golden-orbit-1/assets/panel-surface.webp":                       "12fc2129a700c7e51155c23faee114ce42e26794be9fdd991b4b87f856cc7fc5",
		"hacker-1/theme.yaml":                                            "6e8edfdf8b708547e8484e81b01d3946abb45ad48f27f43e92b99ffcad823e0d",
		"hacker-1/assets/server-room-desktop.webp":                       "d91655bb3f36b16829b7bde964727a1d1abe909e929b9855e226b0fcebc9027c",
		"hacker-1/assets/server-room-mobile.webp":                        "fdc3ad2e9eaf5380bc8d7de2f22998ee33e73734fe77bbf901cfc1234f6858b8",
		"retro-arcade-2/theme.yaml":                                      "ff75753c9f8360726bedaf7f98327c375468b2bea10fbe6464d5bc31c78fd1ad",
		"retro-arcade-2/assets/planet-saturn.svg":                        "c7365b686b202e9a9aaec014504dd871b15c524b9462c9a0482aa9a1853e9ea0",
		"retro-arcade-2/assets/planets.svg":                              "686639a9ff4f6291af624497e41dec88938e775ec74e274558bde26cbbc99464",
		"retro-arcade-2/assets/ship-fighter.svg":                         "e2a36b501493a4ddee88c448ae7056cebb03312e34f8a3bf5aba2b2c8852a7bb",
		"retro-arcade-2/assets/ship-interceptor.svg":                     "d4b0427ce393de85eba73e5946c03e0590f8970371d6b82ca1bf8a70afd607f7",
		"retro-arcade-2/assets/ship-scout.svg":                           "cf88b78743a5f4fe223a4b76059a7c475822d3cda530b16cca4542eabb7f1efa",
		"retro-arcade-2/assets/starfield.svg":                            "58480f0d9fade514009d110bbdf55c563524382a7993c4c2503abec98a09b57c",
		"tactile-cyan-1/theme.yaml":                                      "4ea760fc7ce945d58933f2f781dbf83b0197f764a396ea398226131fed23c5fb",
		"tactile-cyan-1/assets/tactile-cyan-bg.webp":                     "b13204ba4682e0a6660df815e7e044e924298a2f825d564c2fed9b2a4ef35c05",
		"orbital-amber-1/theme.yaml":                                     "e1c7b0aa2cfeb826632ec8a3eb67f54bd9dce69cecc1d5e1dbd1c07cbfe19c70",
		"orbital-amber-1/assets/orbital-amber-bg.webp":                   "c2127b096ab0d4aa5c2e977376c59e2b94d6c1c60ee52f50a9ce13e273dfc36c",
		"orbital-amber-2/theme.yaml":                                     "7cba71dd3577c7c6f7240b71ea28c74bb623afbab0af54245e75f2ef2dc2337a",
		"orbital-amber-2/assets/orbital-amber-2-bg.webp":                 "6ffd41d638acfc151dac88ef3f0aec88292d3e1bfec784b4243617edc73fa708",
		"raumpatrouille-1/theme.yaml":                                    "196121eab96dee34b39879923c48f2401bad95f2d09d9e66317731d22437cb32",
		"raumpatrouille-1/assets/canvas-desktop.webp":                    "fab3b66a619ad35bd9258fe77839a331046bed5a8a54aad377c1471fa597ea7c",
		"raumpatrouille-1/assets/canvas-mobile.webp":                     "fe1fbb8efaa02b50bcb8e72dca1b03b3346545c9d3bcac19b691d7904f9e04be",
		"raumpatrouille-1/assets/control-primary.webp":                   "ddf2534962c729002592af7102e925bf97f67b914106df0b9320c31dc7fa321d",
		"raumpatrouille-1/assets/control-secondary.webp":                 "0bbedb33eaf1110759ad8d6dc02698bde275068d8bfec04581090d4a97109f3f",
		"raumpatrouille-1/assets/field-recess.webp":                      "6ca682a68dbb1ab33213dfd918b1296f99c6e736af3501b058e2a1f56bd445a5",
		"raumpatrouille-1/assets/panel-frame.webp":                       "388ce3f3745fd46f41eba45446ca5485ccc40568bffd24a30578259dc56617b6",
		"raumpatrouille-1/assets/panel-surface.webp":                     "ca471627b796c3e24c385f734c514edb30cd58b8e568f863da8b409c8bc5b263",
		"raumpatrouille-2/theme.yaml":                                    "bd8396b0329ad5ded2c68449aea21b8bc6a179435460849f4af0112ad161cc5d",
		"raumpatrouille-2/assets/canvas-desktop.webp":                    "1a7f3b3e61981268cbfa891b3d4ccb1409aab573463d73cf9f903fc9437e8845",
		"raumpatrouille-2/assets/canvas-mobile.webp":                     "829a8c519520bbeaa196c9cf3ee092bb226a7238bc140fb020b153058b5daaa3",
		"raumpatrouille-2/assets/orion.webp":                             "2f107275a5e0c685d266ab600bcaf8231aeab6119641adc2388ea7e399d78d82",
		"retro-telemetry-1/theme.yaml":                                   "487f70bf9e4c2c943f3421afd08413c64c9650780b60a24c71eade94ff47ab53",
		"retro-telemetry-1/assets/retro-telemetry-bg.webp":               "98df5d4a96a7c31760215749eed91a496e0860814b37256c907e31a6a17e39bf",
		"rsi-megademo-1/theme.yaml":                                      "6496ca23b66873b7fc658070d1541b3e599038e0c40c9a335bcda5d12b696090",
		"rsi-megademo-1/assets/control-primary.webp":                     "52110534a99c5c145deacfda061f5d36c58ac3ebd18b62f4dcb7de68b576e1a5",
		"rsi-megademo-1/assets/control-secondary.webp":                   "5721cc3c4452d08eadbd80d8d0eb1c5fe6bb1c0c5f41d386c0566c13122998f0",
		"rsi-megademo-1/assets/decrunch.svg":                             "00a9974055df0694a332fa5c836f514b91a070fd862194186f9499cb1c3c1852",
		"rsi-megademo-1/assets/field-recess.webp":                        "d0e44720cfb437eede2e5b7901c5cbb723afead1454ebc1953cdcb4bc6875ea8",
		"rsi-megademo-1/assets/panel-frame.webp":                         "f642ebe37a34d9bc92fb653086672befa2409a5d303bcb31528f93396df07d39",
		"rsi-megademo-1/assets/panel-surface.webp":                       "d256012c21b70e73c551e6adbe7a4a65f66b05201fa4301d7cf4cfe4c3c1ab20",
		"rsi-megademo-1/assets/flame.svg":                                "47e458f1afbf0abafa8f4fdaf96b9737c55aa347fc0df958a6c0a8a12a48099c",
		"rsi-megademo-1/assets/loader.webp":                              "8873772c9899b937ed7d29e67aff05c506ae51b9b8a137877ce1c15960b85286",
		"rsi-megademo-1/assets/loading.svg":                              "5ab2c09ad7d1d72ffe74a25aeed3eb892fb0cebd046c09f5b0ee426df94ebb0c",
		"astro-visor-1/theme.yaml":                                       "a460a32f6a110150c7762d4ab943e011d6672be6629b42b7fe021012a43ca65c",
		"astro-visor-1/assets/astro-visor-bg.webp":                       "b44e489c9f12811cf919fc470fee4c9e187c458731f283f3f11a9495604c10f1",
		"noir-observatory-1/theme.yaml":                                  "98d999e9492db7f6f92f557313e2baf86f4f50428fe1dff7612e21977e2463e7",
		"noir-observatory-1/assets/noir-observatory-bg.webp":             "e846628852ce9229daccbc3dc6d604f79b6e0ae557d9452dd77edde8cd120d21",
		"matrix-1/theme.yaml":                                            "7a39ec448a2784481309146ae6c33996aac16a38f1cb5e8f8cede081bf60cef1",
		"matrix-1/assets/canvas-desktop.webp":                            "fa3dd8e4ded580196b22c0543d1fedc2e9a32ba5246931fbea446ce2a6c0bef0",
		"matrix-1/assets/canvas-mobile.webp":                             "955c13ec2c128c7fb3c3d0d686e89cdd70f13c392896319e5b57c3540f4df3be",
		"matrix-1/assets/control-primary.webp":                           "73cec74064c14d51f4b98dfba8c4a634d62b8ea8bfe8214bfef57bac898e84f6",
		"matrix-1/assets/control-secondary.webp":                         "613a88d9e124d815bfe0a72ec9b64904e22c7ffcef02ae22dc32abdeb06bfd85",
		"matrix-1/assets/field-recess.webp":                              "a79d27ad1d828e4cf23c85cb4f6c90c70f229ac638b678d7f1c79a12c551de98",
		"matrix-1/assets/panel-frame.webp":                               "27d7b6df03b6689baf4a6c6248e611a593426e828eac983c372df64039f4f287",
		"matrix-1/assets/panel-surface.webp":                             "5d849acc19f3e7a8cb55459566ecdc4d078ef02ba9d55aa602d01bcea8d803d2",
		"matrix-1/assets/rain-far.webp":                                  "0b88cd8a000cdb35601aeaa4cd1b348508b1dbb334ec3f97614f7260097b55ed",
		"matrix-1/assets/rain-near.webp":                                 "84e29d337cf5d80438161c14dc7c8c073e122f2c147db7a1fa9ae8c35a407a16",
		"winter-1/theme.yaml":                                            "e23aced00615f6ffe8c685f1db15c4534b3020e62b510c556327047e9708b2ca",
		"winter-1/assets/comet.svg":                                      "b44c47ee17e74881eecfbe98dbf8301176e767c0c5f670801b2632afcdfd36ff",
		"winter-1/assets/night-desktop.webp":                             "66f87cc42258b8a259430320292820b299a51178bdeefdf2015d56a5975727c4",
		"winter-1/assets/night-mobile.webp":                              "234e3a44ad46db2c5aae39f7094b8ebe9b9f5319252f569a825e2118127c1b45",
		"winter-1/assets/snow.svg":                                       "1188a9a5ed51ed8dea97c591a3f3eeedd13c9980fe98ee9493a85b4ab62dbc54",
		"winter-1/assets/snowman-base.webp":                              "f77bf07d594655fdef03abb83a53066d9037a8921bfa48f0dd7f23b9ada3556d",
		"winter-1/assets/snowman.webp":                                   "9d9de457c44fc256a8a232c7dc38925fad032156b538447f3bbb680772d77762",
	}
	for _, id := range bundledIDs {
		if _, ok := fingerprints[id+"/theme.yaml"]; !ok {
			t.Errorf("missing metadata fingerprint for %s", id)
		}
	}
	err := fs.WalkDir(assets, "assets/themes", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || strings.HasSuffix(name, "/theme.css") {
			return nil
		}
		if _, ok := fingerprints[strings.TrimPrefix(name, "assets/themes/")]; !ok {
			t.Errorf("unverified bundled file %s", name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for file, fingerprint := range fingerprints {
		data, err := assets.ReadFile("assets/themes/" + file)
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != fingerprint {
			t.Errorf("bundled %s changed: %s", file, got)
		}
	}
}

func TestThemeReferencesArePortableAndPublic(t *testing.T) {
	catalog := newCatalog(t, nil)
	mux := http.NewServeMux()
	mux.Handle("/nested/skin/", http.StripPrefix("/nested/skin", catalog.Handler(nil)))
	urls := regexp.MustCompile(`url\(\s*['"]?([^'")\s]+)['"]?\s*\)`)
	appBindings := regexp.MustCompile(`\.(epg-[\w-]+|timer-[\w-]+|recording-[\w-]+|watchtv[\w-]*|page-[\w-]+|channels?-[\w-]+|nav-channel-form|timeline-[\w-]+)\b|/static/`)
	for _, theme := range catalog.Themes() {
		t.Run(theme.ID, func(t *testing.T) {
			css, err := assets.ReadFile("assets/themes/" + theme.ID + "/theme.css")
			if err != nil {
				t.Fatal(err)
			}
			if match := appBindings.Find(css); match != nil {
				t.Fatalf("theme requires application-specific binding %q", match)
			}
			for _, match := range urls.FindAllStringSubmatch(string(css), -1) {
				reference := match[1]
				if strings.HasPrefix(reference, "data:") || strings.HasPrefix(reference, "https://") {
					continue
				}
				parsed, err := url.Parse(reference)
				if err != nil {
					t.Fatal(err)
				}
				if strings.HasPrefix(parsed.Path, "../../fonts/") {
					name := strings.TrimPrefix(parsed.Path, "../../fonts/")
					if !fs.ValidPath(name) || fontType(name) == "" {
						t.Fatalf("nonportable font reference %q", reference)
					}
					expected, err := assets.ReadFile("assets/fonts/" + name)
					if err != nil {
						t.Fatal(err)
					}
					got := response(mux, http.MethodGet, "/nested/skin/fonts/"+name)
					if got.Code != http.StatusOK || got.Body.String() != string(expected) || got.Header().Get("Content-Type") != fontType(name) {
						t.Fatalf("mounted font %q: %d", reference, got.Code)
					}
					continue
				}
				if parsed.IsAbs() || !fs.ValidPath(parsed.Path) || !strings.HasPrefix(parsed.Path, "assets/") {
					t.Fatalf("nonportable asset reference %q", reference)
				}
				expected, err := assets.ReadFile(path.Join("assets/themes", theme.ID, parsed.Path))
				if err != nil {
					t.Fatal(err)
				}
				got := response(mux, http.MethodGet, "/nested/skin/themes/"+theme.ID+"/"+reference)
				if got.Code != http.StatusOK || got.Body.String() != string(expected) {
					t.Fatalf("mounted asset %q: %d", reference, got.Code)
				}
				if got.Header().Get("Content-Type") != publicThemeType(parsed.Path) {
					t.Errorf("wrong content type for %q", reference)
				}
			}
		})
	}
}

func TestWholeOverrideDoesNotBorrowBundledArtwork(t *testing.T) {
	for id, artwork := range map[string]string{
		"crt-starfield-1":       "crt-sky.webp",
		"funny-raccoon-1":       "raccoon-selfie.webp",
		"golden-orbit-1":        "canvas-desktop.webp",
		"hacker-1":              "server-room-desktop.webp",
		"leather-style-red-1":   "editorial-desktop.webp",
		"leather-style-black-1": "editorial-desktop.webp",
		"tactile-cyan-1":        "tactile-cyan-bg.webp",
		"orbital-amber-1":       "orbital-amber-bg.webp",
		"orbital-amber-2":       "orbital-amber-2-bg.webp",
		"raumpatrouille-1":      "canvas-desktop.webp",
		"raumpatrouille-2":      "orion.webp",
		"retro-telemetry-1":     "retro-telemetry-bg.webp",
		"rsi-megademo-1":        "loader.webp",
		"astro-visor-1":         "astro-visor-bg.webp",
		"noir-observatory-1":    "noir-observatory-bg.webp",
		"matrix-1":              "canvas-desktop.webp",
		"winter-1":              "night-desktop.webp",
	} {
		t.Run(id, func(t *testing.T) {
			asset := "/themes/" + id + "/assets/" + artwork
			bundled := newCatalog(t, nil).Handler(nil)
			if got := response(bundled, http.MethodGet, asset); got.Code != http.StatusOK {
				t.Fatal("bundled artwork unavailable")
			}
			override := newCatalog(t, overrideTheme(id, "Local Theme", ":root {}")).Handler(nil)
			if got := response(override, http.MethodGet, asset); got.Code != http.StatusNotFound {
				t.Fatalf("incomplete local override borrowed bundled artwork: %d", got.Code)
			}
		})
	}
}
