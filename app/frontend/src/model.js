import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import { STLLoader } from "three/addons/loaders/STLLoader.js";
import { OBJLoader } from "three/addons/loaders/OBJLoader.js";
import { GLTFLoader } from "three/addons/loaders/GLTFLoader.js";
import { PLYLoader } from "three/addons/loaders/PLYLoader.js";
import { TDSLoader } from "three/addons/loaders/TDSLoader.js";
import { ColladaLoader } from "three/addons/loaders/ColladaLoader.js";
import { ThreeMFLoader } from "three/addons/loaders/3MFLoader.js";
import { AMFLoader } from "three/addons/loaders/AMFLoader.js";
import { VRMLLoader } from "three/addons/loaders/VRMLLoader.js";

const params = new URLSearchParams(location.search);
const url = params.get("url") || "";
const host = document.getElementById("c");
const msg = document.getElementById("msg");

function say(text) {
    msg.textContent = text;
    msg.hidden = !text;
}

const renderer = new THREE.WebGLRenderer({ antialias: true });
renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
renderer.setSize(window.innerWidth, window.innerHeight);
renderer.outputColorSpace = THREE.SRGBColorSpace;
host.appendChild(renderer.domElement);

const scene = new THREE.Scene();
scene.background = new THREE.Color(
    document.documentElement.dataset.theme === "dark" ? 0x1c1c1e : 0xf2f2f7
);

/* 父窗口切换深浅色时跟着变 */
window.addEventListener("message", (e) => {
    const d = e && e.data;
    if (d && d.type === "omnipk-theme" && (d.theme === "dark" || d.theme === "light")) {
        document.documentElement.setAttribute("data-theme", d.theme);
        scene.background = new THREE.Color(d.theme === "dark" ? 0x1c1c1e : 0xf2f2f7);
    }
});

const camera = new THREE.PerspectiveCamera(45, window.innerWidth / window.innerHeight, 0.01, 1e7);
camera.position.set(3, 2, 4);

const controls = new OrbitControls(camera, renderer.domElement);
controls.enableDamping = true;
controls.dampingFactor = 0.08;
controls.screenSpacePanning = true;

scene.add(new THREE.HemisphereLight(0xffffff, 0x8a8a8f, 2.4));
const key = new THREE.DirectionalLight(0xffffff, 2.2);
key.position.set(4, 7, 5);
scene.add(key);
const fill = new THREE.DirectionalLight(0xffffff, 0.9);
fill.position.set(-5, 2, -4);
scene.add(fill);

const material = new THREE.MeshStandardMaterial({
    color: 0x007aff,
    roughness: 0.55,
    metalness: 0.05,
});

function frameObject(object) {
    scene.add(object);

    const box = new THREE.Box3().setFromObject(object);
    if (!box.isEmpty()) {
        const size = box.getSize(new THREE.Vector3());
        const center = box.getCenter(new THREE.Vector3());
        object.position.sub(center);

        const maxDim = Math.max(size.x, size.y, size.z) || 1;
        camera.near = maxDim / 1000;
        camera.far = maxDim * 200;
        const dist = maxDim * 2.1;
        camera.position.set(dist * 0.75, dist * 0.55, dist * 0.85);
        camera.updateProjectionMatrix();

        controls.target.set(0, 0, 0);
        controls.minDistance = maxDim * 0.15;
        controls.maxDistance = maxDim * 12;
        controls.update();

        const grid = new THREE.GridHelper(maxDim * 2.4, 24, 0xc7c7cc, 0xe3e3e8);
        grid.position.y = -size.y / 2;
        scene.add(grid);
    }
    say("");
}

function fail(err) {
    console.error(err);
    say("无法加载这个模型（格式或文件可能不受支持）");
}

function loadSTL(u) {
    new STLLoader().load(
        u,
        (geometry) => {
            geometry.computeVertexNormals();
            frameObject(new THREE.Mesh(geometry, material));
        },
        undefined,
        fail
    );
}

function loadOBJ(u) {
    new OBJLoader().load(
        u,
        (group) => {
            group.traverse((child) => {
                if (child.isMesh) child.material = material;
            });
            frameObject(group);
        },
        undefined,
        fail
    );
}

function loadGLTF(u) {
    new GLTFLoader().load(
        u,
        (gltf) => frameObject(gltf.scene || gltf.scenes[0]),
        undefined,
        fail
    );
}

function loadPLY(u) {
    new PLYLoader().load(
        u,
        (geometry) => {
            geometry.computeVertexNormals();
            frameObject(new THREE.Mesh(geometry, material));
        },
        undefined,
        fail
    );
}

function loadTDS(u) {
    new TDSLoader().load(
        u,
        (group) => {
            group.traverse((child) => {
                if (child.isMesh) child.material = material;
            });
            frameObject(group);
        },
        undefined,
        fail
    );
}

function loadCollada(u) {
    new ColladaLoader().load(u, (collada) => frameObject(collada.scene), undefined, fail);
}

function loadThreeMF(u) {
    new ThreeMFLoader().load(u, (group) => frameObject(group), undefined, fail);
}

function loadAMF(u) {
    new AMFLoader().load(u, (group) => frameObject(group), undefined, fail);
}

function loadVRML(u) {
    new VRMLLoader().load(u, (object) => frameObject(object), undefined, fail);
}

/* OFF：几行文本的简单多边形格式，three 没有 loader，这里手写 */
function loadOFF(u) {
    fetch(u)
        .then((r) => r.text())
        .then((text) => {
            const clean = text
                .split(/\r?\n/)
                .filter((line) => !line.trim().startsWith("#"))
                .join(" ");
            const tokens = clean.split(/\s+/).filter(Boolean);
            let i = 0;
            let head = tokens[i++];
            if (head === "OFF" || head === "COFF") head = tokens[i++];
            const nv = parseInt(head, 10);
            const nf = parseInt(tokens[i++], 10);
            i += 1; // edges
            if (!Number.isFinite(nv) || !Number.isFinite(nf) || nv <= 0) throw new Error("bad OFF");

            const verts = new Float32Array(nv * 3);
            for (let k = 0; k < nv; k += 1) {
                verts[k * 3] = Number(tokens[i++]);
                verts[k * 3 + 1] = Number(tokens[i++]);
                verts[k * 3 + 2] = Number(tokens[i++]);
            }
            const idx = [];
            for (let k = 0; k < nf; k += 1) {
                const count = parseInt(tokens[i++], 10);
                const face = [];
                for (let t = 0; t < count; t += 1) face.push(parseInt(tokens[i++], 10));
                for (let t = 1; t < count - 1; t += 1) idx.push(face[0], face[t], face[t + 1]);
            }

            const geo = new THREE.BufferGeometry();
            geo.setAttribute("position", new THREE.BufferAttribute(verts, 3));
            geo.setIndex(idx);
            geo.computeVertexNormals();
            frameObject(new THREE.Mesh(geo, material));
        })
        .catch(fail);
}

const name = params.get("name") || url.split("?")[0];
const ext = (name.split(".").pop() || "").toLowerCase();
if (!url) {
    fail();
} else if (ext === "stl") {
    loadSTL(url);
} else if (ext === "obj") {
    loadOBJ(url);
} else if (ext === "gltf" || ext === "glb") {
    loadGLTF(url);
} else if (ext === "ply") {
    loadPLY(url);
} else if (ext === "3ds") {
    loadTDS(url);
} else if (ext === "dae") {
    loadCollada(url);
} else if (ext === "3mf") {
    loadThreeMF(url);
} else if (ext === "amf") {
    loadAMF(url);
} else if (ext === "wrl" || ext === "vrml") {
    loadVRML(url);
} else if (ext === "off") {
    loadOFF(url);
} else {
    say("不支持这种模型格式");
}

function resize() {
    camera.aspect = window.innerWidth / window.innerHeight;
    camera.updateProjectionMatrix();
    renderer.setSize(window.innerWidth, window.innerHeight);
}
window.addEventListener("resize", resize);

renderer.setAnimationLoop(() => {
    controls.update();
    renderer.render(scene, camera);
});
