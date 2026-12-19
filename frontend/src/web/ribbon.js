import {
  BufferAttribute,
  BufferGeometry,
  Mesh,
  OrthographicCamera,
  Scene,
  ShaderMaterial,
  Texture,
  Vector2,
  WebGLRenderer,
} from 'three';

// Blender's projection is orthographic. Positions are in the camera basis at
// rest, so the baked Cycles pass and the real-time model have identical framing.
function unpack(buffer, chip) {
  const view = new DataView(buffer);
  let offset = 0;
  function number(type) {
    const n = view[type](offset, true);
    offset += 4;
    return n;
  }
  return Array.from({ length: chip ? 2 : 5 }, (_, i) => {
    const center = i < 2 ? [0, 0, 0] : Array.from({ length: 3 }, () => number('getFloat32'));
    const vertices = number('getUint32');
    const count = number('getUint32');
    const xyz = new Int16Array(buffer, offset, vertices * 3);
    offset += vertices * 6;
    const elements = new Uint16Array(buffer, offset, count);
    offset += count * 2;
    const geo = new BufferGeometry();
    geo.setAttribute(
      'position',
      new BufferAttribute(
        Float32Array.from(xyz, (v) => v / 7000),
        3,
      ),
    );
    geo.setIndex(new BufferAttribute(elements, 1));
    geo.computeVertexNormals();
    return { geo, center };
  });
}

const vertexShader = `
  uniform vec2 span, origin;
  varying vec2 tex;
  varying vec3 n, local;
  void main() {
    tex = (position.xy + origin) / span + 0.5;
    n = normalMatrix * normal;
    local = position;
    gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
  }
`;
const fragmentShader = `
  uniform sampler2D bake;
  uniform float part, time, silicon;
  varying vec2 tex;
  varying vec3 n, local;
  float soft(float x, float size) {
    return exp(-x * x / (size * size));
  }
  void main() {
    vec4 image = texture2D(bake, tex);
    if (image.a < .08) discard;
    vec3 rgb = image.rgb;
    vec3 normal = normalize(n);
    vec3 refl = reflect(vec3(0.,0.,-1.), normal);
    if (silicon>.5) {
      float z=local.z*.82904-local.y*.55919;
      vec2 planar=vec2(local.x*.84805+z*.52992,local.x*.52992-z*.84805);
      float height=local.y*.82904+local.z*.55919;
      if(part<.5){
        float strip=soft(planar.x+.42*planar.y+refl.x*.14-2.8*sin(.79*time),.28);
        rgb+=vec3(.17,.19,.24)*strip+.035*soft(height-1.,.02);
      }else{
        float pulse=soft(max(abs(planar.x),abs(planar.y))-1.16-fract(time*.53)*1.35,.14);
        rgb+=vec3(.18,.24,.34)*pulse*smoothstep(-.38,-.03,height);
      }
    } else if (part < 0.5) {
      // Long studio reflection that follows the normals of the curved lens.
      float light = refl.x*.85 + refl.y*.24 + local.x*.29 + local.y*.07;
      float highlight = soft(light-.47*sin(.76*time)-.26, .16);
      float rim = pow(1.-clamp(normal.z,0.,1.),3.);
      rgb += vec3(.15,.19,.21)*highlight*(.34+.66*rim);
      rgb += vec3(.1,.21,.19)*rim;
    } else if (part < 1.5) {
      // Inverse of the studio camera basis, restricted to the two LED tracks.
      float depth = local.z*.951057 - local.y*.309017;
      float across = local.x*.857167 + depth*.515038;
      float front = local.x*.515038 - depth*.857167;
      float z = local.y*.951057 + local.z*.309017 - .32;
      float slot = min(abs(z+.066),abs(z+.604));
      float marker = -.54 + .99*sin(time*1.9+z*1.6);
      float energy = soft(slot,.029)*soft(across-marker,.19)*smoothstep(1.68,1.78,front);
      float pulse = (.6+.4*sin(time*1.5))*soft(length(vec2(front,across))-1.34,.09);
      rgb += vec3(.48,.55,.56)*energy + vec3(.05,.14,.17)*pulse*smoothstep(.05,.15,z);
    } else {
      rgb += .16*soft(refl.y+.38*sin(time*.9+part),.27);
    }
    gl_FragColor = vec4(rgb, smoothstep(.08,.68,image.a));
  }
`;

export function studio(canvas, gl, buffer, images, chip = false) {
  const parts = unpack(buffer, chip);
  const renderer = new WebGLRenderer({ canvas, context: gl, antialias: true, alpha: true });
  renderer.debug.onShaderError = () => {
    throw new Error('Cloud shader compilation failed');
  };
  const scene = new Scene();
  const camera = new OrthographicCamera(-4.325, 4.325, 3.46, -3.46, 0.1, 32);
  camera.position.z = 12;
  const time = { value: 0 };
  const textures = images.map((image) => {
    const texture = new Texture(image);
    texture.anisotropy = Math.min(renderer.capabilities.getMaxAnisotropy(), 4);
    texture.needsUpdate = true;
    return texture;
  });
  const spans = chip
    ? [
        [8.65, 6.92],
        [8.65, 6.92],
      ]
    : [
        [5.4, 4.5],
        [6, 3],
        [8.65, 6.92],
      ];
  const meshes = parts.map(({ geo, center }, i) => {
    const layer = Math.min(2, i);
    const material = new ShaderMaterial({
      vertexShader,
      fragmentShader,
      transparent: true,
      uniforms: {
        bake: { value: textures[layer] },
        part: { value: i },
        silicon: { value: chip ? 1 : 0 },
        time,
        origin: { value: new Vector2(center[0], center[1]) },
        span: { value: new Vector2(...spans[layer]) },
      },
    });
    const mesh = new Mesh(geo, material);
    mesh.position.set(...center);
    scene.add(mesh);
    return mesh;
  });
  const [cloud, base] = meshes;
  return {
    resize(w) {
      const pixels = Math.round(Math.min(w * Math.min(2.5, devicePixelRatio * 1.35), 1620));
      renderer.setSize(pixels, Math.round(pixels * 0.8), false);
    },
    draw(t, x, y) {
      time.value = t;
      if (chip) {
        const lift = 0.146 * Math.sin(t * 1.26);
        cloud.position.set(x * 0.085, lift - y * 0.072, 0.06);
        base.position.set(x * 0.038, lift * 0.16 - y * 0.02, 0);
        const turn = 0.036 * Math.sin(0.72 * t) + x * 0.065;
        cloud.rotation.set(y * 0.046, turn, x * 0.024);
        base.rotation.set(y * 0.031, turn * 0.7, x * 0.024);
        renderer.render(scene, camera);
        return;
      }
      cloud.position.set(x * 0.11, 1.056 + 0.092 * Math.sin(t * 1.31) - y * 0.068, 0.34);
      cloud.rotation.set(
        0.028 * Math.sin(t * 0.83) + 0.051 * y,
        0.069 * Math.sin(t * 0.78) + 0.103 * x,
        -0.02 * x,
      );
      base.position.set(x * 0.025, -1.56 - y * 0.024, -0.5);
      base.rotation.set(0.011 * y, 0.018 * x, 0);
      for (let i = 2; i < meshes.length; i++) {
        const [cx, cy] = parts[i].center;
        const m = meshes[i];
        m.position.x = cx + 0.06 * Math.cos(t * 0.74 + i) + x * (i === 2 ? 0.06 : 0.16);
        m.position.y = cy + 0.156 * Math.sin(t * 1.07 + i * 2.2) - y * 0.14;
        m.rotation.set(0.15 * Math.sin(t + i), 0.21 * Math.cos(t * 0.89 + i), 0.32 * Math.cos(t * 0.64 + i));
      }
      renderer.render(scene, camera);
    },
    dispose() {
      for (const mesh of meshes) {
        mesh.geometry.dispose();
        mesh.material.dispose();
      }
      for (const texture of textures) texture.dispose();
      renderer.dispose();
      // Each slide owns its canvas. Release its GPU context when switching slides.
      if (!gl.isContextLost()) renderer.forceContextLoss();
    },
  };
}
