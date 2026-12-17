package main

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// ---------------------------------------------------------------- 3D

func genModel(ext, path string) (string, string, error) {
	switch ext {
	case "stl":
		return "ok", "ASCII STL（四面体）", writeFile(path, []byte(stlSample))
	case "obj":
		return "ok", "OBJ（四面体 + 法线）", writeFile(path, []byte(objSample))
	case "ply":
		return "ok", "ASCII PLY（四面体）", writeFile(path, []byte(plySample))
	case "gltf":
		data, err := gltfSample()
		if err != nil {
			return "", "", err
		}
		return "ok", "glTF 2.0 JSON（内嵌 buffer 的三角形）", writeFile(path, data)
	case "off":
		return "ok", "OFF（四面体）", writeFile(path, []byte(offSample))
	case "wrl", "vrml":
		return "ok", "VRML 2.0（Box）", writeFile(path, []byte(wrlSample))
	case "dae":
		return "ok", "COLLADA（单个三角网格）", writeFile(path, []byte(daeSample))
	case "3mf":
		return gen3MF(path)
	case "amf":
		return "ok", "AMF XML（四面体）", writeFile(path, []byte(amfSample))
	case "glb":
		data, err := glbSample()
		if err != nil {
			return "", "", err
		}
		return "ok", "glTF 2.0 二进制（GLB，三角形）", writeFile(path, data)
	case "3ds":
		return skipWithPlaceholder(path, ext, "需要真实样本（3DS 二进制无法手工生成）")
	}
	return skipWithPlaceholder(path, ext, "需要真实 3D 样本")
}

const stlSample = `solid omnip_tetra
  facet normal 0 0 -1
    outer loop
      vertex 0 0 0
      vertex 1 0 0
      vertex 0 1 0
    endloop
  endfacet
  facet normal 0 -1 0
    outer loop
      vertex 0 0 0
      vertex 0 0 1
      vertex 1 0 0
    endloop
  endfacet
  facet normal -1 0 0
    outer loop
      vertex 0 0 0
      vertex 0 1 0
      vertex 0 0 1
    endloop
  endfacet
  facet normal 1 1 1
    outer loop
      vertex 1 0 0
      vertex 0 0 1
      vertex 0 1 0
    endloop
  endfacet
endsolid omnip_tetra
`

const objSample = `# OmniPeek OBJ 样本
mtllib none.mtl
o tetra
v 0 0 0
v 1 0 0
v 0 1 0
v 0 0 1
vn 0 0 -1
vn 0 -1 0
vn -1 0 0
vn 0.577 0.577 0.577
f 1//1 2//1 3//1
f 1//2 4//2 2//2
f 1//3 3//3 4//3
f 2//4 4//4 3//4
`

const plySample = `ply
format ascii 1.0
comment OmniPeek PLY 样本
element vertex 4
property float x
property float y
property float z
element face 4
property list uchar int vertex_indices
end_header
0 0 0
1 0 0
0 1 0
0 0 1
3 0 2 1
3 0 1 3
3 0 3 2
3 1 2 3
`

const offSample = `OFF
4 4 0
0 0 0
1 0 0
0 1 0
0 0 1
3 0 2 1
3 0 1 3
3 0 3 2
3 1 2 3
`

const wrlSample = `#VRML V2.0 utf8
# OmniPeek VRML 样本
Shape {
  appearance Appearance {
    material Material { diffuseColor 0.2 0.55 1.0 }
  }
  geometry Box { size 2.0 1.2 3.0 }
}
`

const daeSample = `<?xml version="1.0" encoding="utf-8"?>
<COLLADA xmlns="http://www.collada.org/2005/11/COLLADASchema" version="1.4.1">
  <asset><contributor><authoring_tool>gentestset</authoring_tool></contributor><created>2024-01-02T03:04:05Z</created><modified>2024-01-02T03:04:05Z</modified><unit meter="1"/><up_axis>Y_UP</up_axis></asset>
  <library_geometries>
    <geometry id="tri" name="triangle">
      <mesh>
        <source id="tri-pos">
          <float_array id="tri-pos-array" count="9">0 0 0 1 0 0 0 1 0</float_array>
          <technique_common><accessor source="#tri-pos-array" count="3" stride="3"><param name="X" type="float"/><param name="Y" type="float"/><param name="Z" type="float"/></accessor></technique_common>
        </source>
        <vertices id="tri-verts"><input semantic="POSITION" source="#tri-pos"/></vertices>
        <triangles count="1" material="mat"><input semantic="VERTEX" source="#tri-verts" offset="0"/><p>0 1 2</p></triangles>
      </mesh>
    </geometry>
  </library_geometries>
  <library_visual_scenes>
    <visual_scene id="scene">
      <node id="node"><instance_geometry url="#tri"><bind_material><technique_common><instance_material symbol="mat" target="#mat"/></technique_common></bind_material></instance_geometry></node>
    </visual_scene>
  </library_visual_scenes>
  <scene><instance_visual_scene url="#scene"/></scene>
</COLLADA>
`

const amfSample = `<?xml version="1.0" encoding="utf-8"?>
<amf unit="millimeter" version="1.1">
  <object id="tetra">
    <mesh>
      <vertices>
        <vertex><coordinates><x>0</x><y>0</y><z>0</z></coordinates></vertex>
        <vertex><coordinates><x>10</x><y>0</y><z>0</z></coordinates></vertex>
        <vertex><coordinates><x>0</x><y>10</y><z>0</z></coordinates></vertex>
        <vertex><coordinates><x>0</x><y>0</y><z>10</z></coordinates></vertex>
      </vertices>
      <volume>
        <triangle><v1>0</v1><v2>2</v2><v3>1</v3></triangle>
        <triangle><v1>0</v1><v2>1</v2><v3>3</v3></triangle>
        <triangle><v1>0</v1><v2>3</v2><v3>2</v3></triangle>
        <triangle><v1>1</v1><v2>2</v2><v3>3</v3></triangle>
      </volume>
    </mesh>
  </object>
</amf>
`

func gen3MF(path string) (string, string, error) {
	ct := `<?xml version="1.0" encoding="UTF-8"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="model" ContentType="application/vnd.ms-package.3dmanufacturing-3dmodel+xml"/>
</Types>`
	rels := `<?xml version="1.0" encoding="UTF-8"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rel0" Type="http://schemas.microsoft.com/3dmanufacturing/2013/01/3dmodel" Target="/3D/3dmodel.model"/>
</Relationships>`
	model := `<?xml version="1.0" encoding="UTF-8"?>
<model unit="millimeter" xml:lang="zh-CN" xmlns="http://schemas.microsoft.com/3dmanufacturing/core/2015/02">
<metadata name="Title">OmniPeek 3MF 样本</metadata>
<resources>
<object id="1" name="tetra" type="model">
<mesh>
<vertices>
<vertex x="0" y="0" z="0"/>
<vertex x="10" y="0" z="0"/>
<vertex x="0" y="10" z="0"/>
<vertex x="0" y="0" z="10"/>
</vertices>
<triangles>
<triangle v1="0" v2="2" v3="1"/>
<triangle v1="0" v2="1" v3="3"/>
<triangle v1="0" v2="3" v3="2"/>
<triangle v1="1" v2="2" v3="3"/>
</triangles>
</mesh>
</object>
</resources>
<build><item objectid="1"/></build>
</model>`
	return "ok", "3MF（zip + 3dmodel.model）", createZip(path, []zipEntry{
		{Name: "[Content_Types].xml", Data: []byte(ct)},
		{Name: "_rels/.rels", Data: []byte(rels)},
		{Name: "3D/3dmodel.model", Data: []byte(model)},
	})
}

func gltfSample() ([]byte, error) {
	verts := []float32{
		0, 0, 0,
		1, 0, 0,
		0, 1, 0,
	}
	buf := make([]byte, len(verts)*4)
	for i, v := range verts {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(v))
	}
	uri := "data:application/octet-stream;base64," + base64.StdEncoding.EncodeToString(buf)
	doc := fmt.Sprintf(`{
  "asset": {"version": "2.0", "generator": "gentestset"},
  "scene": 0,
  "scenes": [{"nodes": [0]}],
  "nodes": [{"mesh": 0, "name": "三角面"}],
  "meshes": [{"name": "triangle", "primitives": [{"attributes": {"POSITION": 0}, "mode": 4}]}],
  "buffers": [{"uri": %q, "byteLength": %d}],
  "bufferViews": [{"buffer": 0, "byteOffset": 0, "byteLength": %d, "target": 34962}],
  "accessors": [{"bufferView": 0, "componentType": 5126, "count": 3, "type": "VEC3", "min": [0, 0, 0], "max": [1, 1, 0]}]
}
`, uri, len(buf), len(buf))
	return []byte(doc), nil
}

// ---------------------------------------------------------------- 媒体

func genMedia(ext, path string) (string, string, error) {
	switch ext {
	case "wav":
		return "ok", "1 秒 440Hz PCM WAV（22050Hz 单声道）", writeFile(path, wavSample())
	}
	return skipWithPlaceholder(path, ext, "需要真实音视频样本（无法生成可解码的 mp3/mp4/flac 等）")
}

func wavSample() []byte {
	const (
		sampleRate = 22050
		seconds    = 1
		freq       = 440.0
	)
	n := sampleRate * seconds
	data := make([]byte, n*2)
	for i := 0; i < n; i++ {
		t := float64(i) / sampleRate
		// 简单线性淡入淡出，避免爆音
		env := 1.0
		if t < 0.05 {
			env = t / 0.05
		} else if t > 0.95 {
			env = (1 - t) / 0.05
		}
		v := int16(math.Sin(2*math.Pi*freq*t) * env * 12000)
		binary.LittleEndian.PutUint16(data[i*2:], uint16(v))
	}
	var buf strings.Builder
	buf.WriteString("RIFF")
	binary.Write(&buf, binary.LittleEndian, uint32(36+len(data)))
	buf.WriteString("WAVEfmt ")
	binary.Write(&buf, binary.LittleEndian, uint32(16))
	binary.Write(&buf, binary.LittleEndian, uint16(1)) // PCM
	binary.Write(&buf, binary.LittleEndian, uint16(1)) // mono
	binary.Write(&buf, binary.LittleEndian, uint32(sampleRate))
	binary.Write(&buf, binary.LittleEndian, uint32(sampleRate*2))
	binary.Write(&buf, binary.LittleEndian, uint16(2))
	binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	binary.Write(&buf, binary.LittleEndian, uint32(len(data)))
	out := append([]byte(buf.String()), data...)
	return out
}

// ---------------------------------------------------------------- 字体 / 二进制 / DICOM

func genFont(ext, path string) (string, string, error) {
	var src string
	switch ext {
	case "ttf":
		src = filepath.Join(fontsDir, "arial.ttf")
	case "ttc":
		src = filepath.Join(fontsDir, "msyh.ttc")
	default:
		return skipWithPlaceholder(path, ext, "需要真实字体样本（otf/woff/woff2 无法凭空生成）")
	}
	ok, err := copyIfExists(src, path)
	if err != nil || !ok {
		return skipWithPlaceholder(path, ext, "复制本机字体失败："+errorText(err))
	}
	return "ok", "复制自 " + src, nil
}

func genBin(ext, path string) (string, string, error) {
	var src string
	switch ext {
	case "exe":
		src = filepath.Join(systemDir, "notepad.exe")
	case "dll":
		src = filepath.Join(systemDir, "shell32.dll")
	default:
		return skipWithPlaceholder(path, ext, "需要真实二进制样本（sys/drv/ocx/cpl/scr/so/a/o 未复制）")
	}
	ok, err := copyIfExists(src, path)
	if err != nil || !ok {
		return skipWithPlaceholder(path, ext, "复制本机文件失败："+errorText(err))
	}
	return "ok", "复制自 " + src, nil
}

func genDICOM(path string) (string, string, error) {
	candidates := []string{
		filepath.Join("internal", "previewers", "system", "testdata", "sample.dcm"),
		filepath.Join("app", "internal", "previewers", "system", "testdata", "sample.dcm"),
	}
	for _, src := range candidates {
		if ok, err := copyIfExists(src, path); ok && err == nil {
			return "ok", "复制自 " + filepath.ToSlash(src), nil
		}
	}
	return skipWithPlaceholder(path, "dicom", "找不到系统 testdata/sample.dcm")
}

func errorText(err error) string {
	if err == nil {
		return "未知错误"
	}
	return err.Error()
}

var _ = os.FileMode(0)

// glbSample 生成一个最小 GLB（glTF 2.0 二进制容器）：一个三角形，几何数据放在 BIN chunk 里。
func glbSample() ([]byte, error) {
	verts := []float32{
		0, 0, 0,
		1, 0, 0,
		0, 1, 0,
	}
	bin := make([]byte, 0, 48)
	for _, v := range verts {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], math.Float32bits(v))
		bin = append(bin, b[:]...)
	}
	// 一个索引三角形
	bin = append(bin, 0, 0, 1, 0, 2, 0)
	for len(bin)%4 != 0 {
		bin = append(bin, 0)
	}

	doc := fmt.Sprintf(`{"asset":{"version":"2.0","generator":"gentestset"},"scene":0,"scenes":[{"nodes":[0]}],"nodes":[{"mesh":0,"name":"triangle"}],"meshes":[{"name":"triangle","primitives":[{"attributes":{"POSITION":0},"indices":1,"mode":4}]}],"buffers":[{"byteLength":%d}],"bufferViews":[{"buffer":0,"byteOffset":0,"byteLength":36,"target":34962},{"buffer":0,"byteOffset":36,"byteLength":6,"target":34963}],"accessors":[{"bufferView":0,"componentType":5126,"count":3,"type":"VEC3","min":[0,0,0],"max":[1,1,0]},{"bufferView":1,"componentType":5123,"count":3,"type":"SCALAR"}]}`,
		len(bin))

	// JSON chunk 要按 4 字节对齐，用空格填充
	for len(doc)%4 != 0 {
		doc += " "
	}

	var out []byte
	appendU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		out = append(out, b[:]...)
	}

	total := 12 + 8 + len(doc) + 8 + len(bin)
	appendU32(0x46546C67) // "glTF"
	appendU32(2)
	appendU32(uint32(total))

	appendU32(uint32(len(doc)))
	appendU32(0x4E4F534A) // "JSON"
	out = append(out, doc...)

	appendU32(uint32(len(bin)))
	appendU32(0x004E4942) // "BIN\0"
	out = append(out, bin...)

	return out, nil
}
