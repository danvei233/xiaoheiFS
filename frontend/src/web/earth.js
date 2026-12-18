// Orthographic globe. Geometry is stored in Earth-fixed coordinates, including
// the airborne paths. Projecting into Canvas also works without WebGL.
const { sin, cos, PI, sqrt, acos } = Math;
const turn = 2 * PI,
  rad = PI / 180,
  R = 231;
const site = [
  [116, 40],
  [121, 31],
  [114, 22],
  [140, 36],
  [104, 1],
  [151, -34],
  [73, 19],
  [55, 25],
  [8, 50],
  [37, -1],
  [-122, 38],
  [29, 41],
];
function xyz(lon, lat) {
  lon *= rad;
  lat *= rad;
  return [cos(lat) * sin(lon), sin(lat), cos(lat) * cos(lon)];
}
const hubs = site.map(([lon, lat]) => xyz(lon, lat));
function arc(a, b, height) {
  const p = hubs[a],
    q = hubs[b];
  const angle = acos(p[0] * q[0] + p[1] * q[1] + p[2] * q[2]);
  return Array.from({ length: 85 }, (_, i) => {
    const u = i / 84,
      f = (1 + height * sin(PI * u)) / sin(angle);
    return p.map((v, j) => (sin((1 - u) * angle) * v + sin(u * angle) * q[j]) * f);
  });
}
const paths = [
  [0, 8, 0.27],
  [0, 3, 0.12],
  [3, 10, 0.34],
  [1, 4, 0.16],
  [2, 7, 0.22],
  [7, 9, 0.18],
  [4, 5, 0.26],
  [4, 6, 0.14],
  [11, 7, 0.11],
  [1, 5, 0.32],
].map((args) => arc(...args));
const grid = [];
for (let lon = 0; lon < 360; lon += 20) grid.push(Array.from({ length: 91 }, (_, j) => xyz(lon, j * 2 - 90)));
for (let lat = -80; lat <= 80; lat += 20) grid.push(Array.from({ length: 181 }, (_, j) => xyz(2 * j, lat)));
function land(data) {
  const points = new Int16Array(data);
  const result = [];
  for (let i = 0; i < points.length; i += 2) result.push(xyz(points[i] / 100, points[i + 1] / 100));
  return result;
}
function paint(g, stops) {
  for (const [t, c] of stops) g.addColorStop(t, c);
  return g;
}
function disk(c, x, y, r, fill) {
  c.beginPath();
  c.arc(x, y, r, 0, turn);
  c.fillStyle = fill;
  c.fill();
}
function halo(c, x, y, r, color) {
  disk(
    c,
    x,
    y,
    r,
    paint(c.createRadialGradient(x, y, 0, x, y, r), [
      [0, color],
      [1, 'rgba(80,210,255,0)'],
    ]),
  );
}
function ocean(c) {
  halo(c, 0, 0, 286, '#53c5ff');
  disk(
    c,
    0,
    0,
    R + 6,
    paint(c.createLinearGradient(-160, -230, 80, 220), [
      [0, '#fff'],
      [0.4, '#a0efff'],
      [0.75, '#539efa'],
      [1, '#f9ffff'],
    ]),
  );
  disk(
    c,
    0,
    0,
    R,
    paint(c.createRadialGradient(-105, -192, 0, 30, 35, 300), [
      [0, '#b3faff'],
      [0.26, '#5ad4ff'],
      [0.57, '#228aff'],
      [0.81, '#1059eb'],
      [1, '#0a36b8'],
    ]),
  );
  disk(
    c,
    0,
    0,
    R,
    paint(c.createRadialGradient(0, 0, 0, 0, 0, R), [
      [0, '#0636dc00'],
      [0.72, '#062ec033'],
      [0.87, '#28baff40'],
      [0.965, '#4cdcffad'],
      [0.993, '#b8faffcc'],
      [1, '#fff'],
    ]),
  );
}
function lacquer(c) {
  c.save();
  c.beginPath();
  c.arc(0, 0, R, 0, turn);
  c.clip();
  const light = paint(c.createLinearGradient(5, -235, 0, 160), [
    [0, '#ffffffb0'],
    [0.57, '#efffff13'],
    [1, '#fff0'],
  ]);
  c.beginPath();
  c.ellipse(-63, -173, 264, 127, -0.31, 0, turn);
  c.fillStyle = light;
  c.fill();
  halo(c, -122, -173, 84, '#ffffffbd');
  halo(c, 138, 158, 90, '#79fafc8c');
  c.restore();
  c.lineWidth = 1.8;
  c.strokeStyle = '#fff9';
  c.beginPath();
  c.arc(0, 0, R - 5, 3.48, 5.26);
  c.stroke();
}
function bead(c, x, y, r, color) {
  halo(c, x, y, r * 3.6, '#45f3ffdc');
  disk(c, x, y, r + 1.4, '#edffff');
  disk(
    c,
    x,
    y,
    r,
    paint(c.createRadialGradient(x - r * 0.4, y - r * 0.55, 0, x, y, r), [
      [0, 'white'],
      [0.24, '#b3faff'],
      [0.77, color],
      [1, '#0c59d9'],
    ]),
  );
}
import encoded from '../components/portal/land.txt?raw';
export function globe(canvas) {
  const buffer = Uint8Array.from(atob(encoded), (c) => c.charCodeAt(0)).buffer;
  const dots = land(buffer);
  const c = canvas.getContext('2d', { alpha: true });
  const ringPath = new Path2D();
  const band = new Path2D();
  ringPath.ellipse(0, 0, 350, 85, 0, 0, turn);
  band.ellipse(0, 0, 354, 91, 0, 0, turn);
  function orbit(front, t) {
    c.save();
    c.rotate(-0.346);
    c.beginPath();
    c.rect(-380, front ? 0 : -105, 760, 105);
    c.clip();
    c.lineWidth = 1.6;
    c.strokeStyle = front ? '#fff' : '#ffffffd9';
    c.stroke(ringPath);
    c.lineWidth = 2.6;
    c.strokeStyle = '#74d5ffad';
    c.stroke(band);
    c.beginPath();
    c.ellipse(0, 0, 343, 78, 0, 0, turn);
    c.strokeStyle = '#f1ffffcc';
    c.lineWidth = 0.9;
    c.stroke();
    for (let j = 0; j < 2; j++) {
      const a = 0.41 + t * 0.34 + PI * j;
      if (sin(a) > 0 === front) {
        c.beginPath();
        c.ellipse(0, 0, 350, 85, 0, a - 0.47, a);
        c.strokeStyle = '#fff';
        c.lineWidth = 3;
        c.stroke();
      }
    }
    c.restore();
    // Orbit markers are solid beads even as they cross the ring's equator.
    for (let j = 0; j < 2; j++) {
      const angle = 0.41 + t * 0.34 + PI * j;
      if (sin(angle) > 0 !== front) continue;
      c.save();
      c.rotate(-0.346);
      bead(c, 350 * cos(angle), 85 * sin(angle), 9 + sin(angle) * 3, '#0b95ff');
      c.restore();
    }
  }
  return {
    resize(w) {
      canvas.width = Math.round(Math.min(w * Math.min(2.5, devicePixelRatio * 1.45), 1560));
      canvas.height = Math.round(canvas.width * 0.8);
    },
    draw(t, x, y) {
      c.setTransform(canvas.width / 900, 0, 0, canvas.height / 720, 0, 0);
      c.clearRect(0, 0, 900, 720);
      c.translate(450 + x * 10, 310 + 8 * sin(t * 1.04) + y * 6);
      const yaw = rad * (106 + 24 * sin(t * 0.19) + 15 * x),
        pitch = rad * (20 + 7 * y + 3 * sin(t * 0.4));
      const cy = cos(yaw),
        sy = sin(yaw),
        cp = cos(pitch),
        sp = sin(pitch);
      const roll = -0.12 + 0.038 * sin(0.38 * t);
      function project(v) {
        const d = cy * v[2] + sy * v[0];
        return [(cy * v[0] - sy * v[2]) * R, (sp * d - cp * v[1]) * R, cp * d + sp * v[1]];
      }
      function stroke(points, color, width, limb = false) {
        c.beginPath();
        let pen = false;
        for (const p of points) {
          const [u, v, z] = project(p);
          if (z < 0 && (!limb || u * u + v * v < R * R)) {
            pen = false;
            continue;
          }
          if (pen) c.lineTo(u, v);
          else c.moveTo(u, v);
          pen = true;
        }
        c.strokeStyle = color;
        c.lineWidth = width;
        c.stroke();
      }
      orbit(false, t);
      ocean(c);
      c.save();
      c.rotate(roll);
      for (const l of grid) stroke(l, '#dbfaff4a', 0.82);
      c.beginPath();
      for (const pt of dots) {
        const [u, v, z] = project(pt);
        if (z < 0.068) continue;
        const r = 1.98 * sqrt(z);
        c.moveTo(u + r, v);
        c.arc(u, v, r, 0, turn);
      }
      c.fillStyle = '#dcffffed';
      c.fill();
      for (let i = 0; i < paths.length; i++) {
        const l = paths[i];
        stroke(l, '#126ed663', 3.9, true);
        stroke(l, '#ffffffed', 1.92, true);
        const idx = Math.floor(((t * (0.23 + 0.03 * (i % 4)) + 0.49 * i) % 1) * 84);
        const [u, v, z] = project(l[idx]);
        if (z > 0 || u * u + v * v > R * R) {
          halo(c, u, v, 15, '#fff');
          stroke(l.slice(Math.max(0, idx - 9), idx + 1), '#fff', 3.1, true);
          disk(c, u, v, 3.4, 'white');
        }
      }
      hubs.forEach((p, i) => {
        const [u, v, z] = project(p);
        if (z < 0.035) return;
        const scale = Math.min(z * 2 + 0.24, 1);
        const phase = (t * 0.53 + 0.38 * i) % 1;
        c.strokeStyle = 'rgba(255,255,255,' + (0.9 - 0.9 * phase) + ')';
        c.lineWidth = 2;
        c.beginPath();
        c.arc(u, v, scale * (8 + phase * 15), 0, turn);
        c.stroke();
        bead(c, u, v, 5.5 * scale, '#167bff');
      });
      c.restore();
      lacquer(c);
      orbit(true, t);
    },
    dispose() {},
  };
}
