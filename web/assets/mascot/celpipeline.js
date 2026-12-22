// A port of the cel pipeline of trpg (shaders/cel.slang, lib/color.slang, geometry_mrt.slang,
// shade_ambient.slang) to three.js (WebGL2):
//
//   1. a shadow pass from the key light (depth map),
//   2. a G-buffer pass with six render targets, as geometry_mrt does,
//   3. a full-screen cel pass: cel.slang, translated line by line.
//
// What the pipeline of the game computes elsewhere (ambient, AO, clouds, point lights) is
// reduced to what a mascot needs: a hemisphere ambient colour, a per-material AO, no clouds.
import * as T from './three.module.min.js';

// ---- G-buffer layout --------------------------------------------------------------
//   0 albedo.rgb            roughness.a
//   1 ambient_albedo.rgb    metal.a                (albedo * ambient * ao, as shade_ambient)
//   2 normal.rgb (n*.5+.5)  highlight mask.a       (specular_texture.a of cel.slang)
//   3 object id.rgb         cast shadow.a          (geometry_mrt: object_id, cast_shadow)
//   4 scene.rgb             subsurface.a           (scene_texture)
//   5 ao.r

export const KEY = {
  // the direction the key light travels (cel.slang uses -key_dir as "towards the light")
  dir: new T.Vector3(0.55, -0.7, -0.55).normalize(),
  color: new T.Color(1.0, 0.95, 0.86),
  ev: 0,
  exposure: 1,
  // the ambient light: what the deep shadows are tinted with
  ambient: new T.Color(0.86, 0.62, 0.8).multiplyScalar(0.62),
  up: new T.Color(0.82, 0.74, 0.98).multiplyScalar(0.72),
  down: new T.Color(0.9, 0.62, 0.5).multiplyScalar(0.58),
};

const shared = {
  uLightSpace: { value: new T.Matrix4() },
  uShadowMap: { value: null },
  uShadowTexel: { value: new T.Vector2(1 / 2048, 1 / 2048) },
  uKeyDir: { value: KEY.dir },
  uAmbient: { value: KEY.ambient },
  uUp: { value: KEY.up },
  uDown: { value: KEY.down },
};

// ---- the G-buffer material -----------------------------------------------------------

const GBUF_VERT = /* glsl */ `
#include <common>
#include <skinning_pars_vertex>
uniform mat4 uLightSpace;
uniform vec3 uKeyDir;
out vec3 vWorld;
out vec3 vNormal;
out vec4 vLight;
void main() {
  #include <beginnormal_vertex>
  #include <skinbase_vertex>
  #include <skinnormal_vertex>
  #include <begin_vertex>
  #include <skinning_vertex>
  vec4 w = modelMatrix * vec4(transformed, 1.0);
  vWorld = w.xyz;
  vNormal = transpose(inverse(mat3(modelMatrix))) * objectNormal;
  // geometry_mrt.slang: the shadow position is pushed out along the normal and the light
  vec3 off = normalize(mix(-uKeyDir, normalize(vNormal), abs(uKeyDir.y)));
  vLight = uLightSpace * vec4(w.xyz + off * 0.04, 1.0);
  gl_Position = projectionMatrix * viewMatrix * w;
}`;

const GBUF_FRAG = /* glsl */ `
precision highp float;
precision highp sampler2D;
uniform sampler2D uShadowMap;
uniform vec2 uShadowTexel;
uniform vec3 uKeyDir;
uniform vec3 uAmbient;
uniform vec3 uUp;
uniform vec3 uDown;
uniform vec3 uAlbedo;
uniform float uRough;
uniform float uMetal;
uniform float uSub;
uniform float uAO;
uniform float uUnlit;
in vec3 vWorld;
in vec3 vNormal;
in vec4 vLight;
layout(location = 0) out highp vec4 oAlbedo;
layout(location = 1) out highp vec4 oAmbient;
layout(location = 2) out highp vec4 oNormal;
layout(location = 3) out highp vec4 oObj;
layout(location = 4) out highp vec4 oScene;
layout(location = 5) out highp vec4 oAO;

const int SHADOW_TAPS = 12;
const float SHADOW_RADIUS_TEXELS = 3.0;
const float GOLDEN_ANGLE = 2.39996323;
const float SHADOW_CONSTANT_BIAS = 0.0006;
const float MAX_SLOPE_BIAS = 0.004;

// shadow_calculation of geometry_mrt.slang: 12 taps on a golden-angle spiral, with the
// depth gradient of the receiver as a slope bias.
float shadow_calculation() {
  vec3 coords = vLight.xyz / vLight.w;
  coords = coords * 0.5 + 0.5;
  vec3 dx = dFdx(coords);
  vec3 dy = dFdy(coords);
  if (coords.x < 0.0 || coords.x > 1.0 || coords.y < 0.0 || coords.y > 1.0 || coords.z > 1.0) return 1.0;
  float determinant = dx.x * dy.y - dx.y * dy.x;
  vec2 depth_gradient = vec2(0.0);
  if (abs(determinant) > 1e-12) {
    depth_gradient = vec2(dx.z * dy.y - dy.z * dx.y, dy.z * dx.x - dx.z * dy.x) / determinant;
    float reach = length(depth_gradient) * SHADOW_RADIUS_TEXELS * uShadowTexel.x;
    depth_gradient *= min(1.0, MAX_SLOPE_BIAS / max(reach, 1e-12));
  }
  float shadow = 0.0;
  for (int tap = 0; tap < SHADOW_TAPS; tap++) {
    float radius = sqrt((float(tap) + 0.5) / float(SHADOW_TAPS)) * SHADOW_RADIUS_TEXELS;
    float angle = float(tap) * GOLDEN_ANGLE;
    vec2 offset = vec2(cos(angle), sin(angle)) * radius * uShadowTexel;
    float tap_depth = coords.z + dot(depth_gradient, offset) - SHADOW_CONSTANT_BIAS;
    shadow += step(tap_depth, textureLod(uShadowMap, coords.xy + offset, 0.0).r);
  }
  shadow /= float(SHADOW_TAPS);
  return shadow > 0.95 ? 1.0 : shadow;
}

void main() {
  vec3 n = normalize(vNormal);
  if (!gl_FrontFacing) n = -n;
  vec3 L = normalize(-uKeyDir);
  float shadow = shadow_calculation();
  float ao = uAO;
  float mask = 0.0;
  if (uUnlit > 0.5) {
    // eyes, mouth, cheeks: always in full light, never in shadow
    n = L;
    shadow = 1.0;
    ao = 1.0;
  } else {
    vec3 V = normalize(cameraPosition - vWorld);
    vec3 H = normalize(L + V);
    float shininess = mix(10.0, 260.0, 1.0 - clamp(uRough, 0.0, 1.0));
    float spec = pow(max(dot(n, H), 0.0), shininess) * shadow;
    mask = spec > 0.5 ? 1.0 : 0.0;
  }
  // shade_ambient.slang: the hemisphere ambient colour, times the AO
  float up = clamp(n.y, -1.0, 1.0);
  vec3 ambient = uUp * max(up, 0.0) + uDown * max(-up, 0.0) + uAmbient * (1.0 - abs(up));
  oAlbedo = vec4(uAlbedo, uRough);
  oAmbient = vec4(uAlbedo * ambient * ao, uMetal);
  oNormal = vec4(n * 0.5 + 0.5, mask);
  oObj = vec4(1.0, 1.0, 1.0, shadow);
  oScene = vec4(uAlbedo, uSub);
  oAO = vec4(ao, distance(cameraPosition, vWorld), 0.0, 1.0);
}`;

export function celMaterial({ albedo, rough = 0.7, metal = 0, sub = 0, ao = 1, unlit = false }) {
  return new T.ShaderMaterial({
    glslVersion: T.GLSL3,
    vertexShader: GBUF_VERT,
    fragmentShader: GBUF_FRAG,
    side: T.DoubleSide,
    uniforms: {
      ...shared,
      uAlbedo: { value: new T.Color(albedo) },
      uRough: { value: rough },
      uMetal: { value: metal },
      uSub: { value: sub },
      uAO: { value: ao },
      uUnlit: { value: unlit ? 1 : 0 },
    },
  });
}

// ---- the cel pass: cel.slang, line by line ------------------------------------------

const FULL_VERT = /* glsl */ `
out vec2 vUv;
void main() {
  vUv = uv;
  gl_Position = vec4(position.xy, 0.0, 1.0);
}`;

const CEL_FRAG = /* glsl */ `
precision highp float;
precision highp sampler2D;

uniform sampler2D tAlbedo;
uniform sampler2D tAmbient;
uniform sampler2D tNormal;
uniform sampler2D tObj;
uniform sampler2D tScene;
uniform sampler2D tAO;
uniform vec3 uKeyColor;
uniform float uKeyEv;
uniform vec3 uKeyDir;
uniform float uExposure;
uniform float uMetalShadowThreshold;
uniform int uDebug;
uniform float uOutline;
uniform float uDepthEdge;
uniform vec3 uOutlineColor;
in vec2 vUv;
out vec4 fragColor;

// ---- lib/color.slang
float max3(vec3 c) { return max(max(c.r, c.g), c.b); }
vec3 cube_face(vec3 c) { return c / max(max3(c), 1e-6); }
vec3 linear_srgb_to_oklab(vec3 c) {
  float l = 0.4122214708 * c.r + 0.5363325363 * c.g + 0.0514459929 * c.b;
  float m = 0.2119034982 * c.r + 0.6806995451 * c.g + 0.1073969566 * c.b;
  float s = 0.0883024619 * c.r + 0.2817188376 * c.g + 0.6299787005 * c.b;
  float l_ = pow(l, 1.0 / 3.0);
  float m_ = pow(m, 1.0 / 3.0);
  float s_ = pow(s, 1.0 / 3.0);
  return vec3(
    0.2104542553 * l_ + 0.7936177850 * m_ - 0.0040720468 * s_,
    1.9779984951 * l_ - 2.4285922050 * m_ + 0.4505937099 * s_,
    0.0259040371 * l_ + 0.7827717662 * m_ - 0.8086757660 * s_);
}
vec3 oklab_to_linear_srgb(vec3 c) {
  float l_ = c.x + 0.3963377774 * c.y + 0.2158037573 * c.z;
  float m_ = c.x - 0.1055613458 * c.y - 0.0638541728 * c.z;
  float s_ = c.x - 0.0894841775 * c.y - 1.2914855480 * c.z;
  float l = l_ * l_ * l_;
  float m = m_ * m_ * m_;
  float s = s_ * s_ * s_;
  return vec3(
    +4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
    -0.0041960863 * l - 0.7034186147 * m + 1.7076147010 * s);
}
vec3 oklab_to_oklch(vec3 lab) { return vec3(lab.x, sqrt(lab.y * lab.y + lab.z * lab.z), atan(lab.z, lab.y)); }
vec3 oklch_to_oklab(vec3 lch) { return vec3(lch.x, lch.y * cos(lch.z), lch.y * sin(lch.z)); }
float clamp_chroma_to_gamut(float L, float C, float h, float ceiling) {
  float c_min = 0.0;
  float c_max = C;
  for (int i = 0; i < 10; i++) {
    float c_mid = (c_min + c_max) * 0.5;
    vec3 rgb_test = oklab_to_linear_srgb(oklch_to_oklab(vec3(L, c_mid, h)));
    if (all(greaterThanEqual(rgb_test, vec3(0.0))) && all(lessThanEqual(rgb_test, vec3(ceiling)))) c_min = c_mid;
    else c_max = c_mid;
  }
  return c_min;
}
vec3 srgb_encode(vec3 c) {
  vec3 lo = c * 12.92;
  vec3 hi = 1.055 * pow(c, vec3(1.0 / 2.4)) - 0.055;
  return mix(hi, lo, step(c, vec3(0.0031308)));
}

// ---- cel.slang
const float SHADOW_THRESHOLD = 0.5;
const float AO_DEBAKE_FLOOR = 0.25;
const float AO_DEEP_THRESHOLD = 0.25;
const float CLOUD_MAX_OPACITY = 0.6;
const float HIGHLIGHT_THRESHOLD = 0.5;
const float ORIENTATION_CUTOFF_BIAS = -0.25;
const float METAL_ORIENTATION_CUTOFF_BIAS = -0.0;
const float METAL_SUPER_DARK_CUTOFF = -0.5;
const float METAL_OCCLUSION_SPLIT = 0.5;
const float METAL_NOL_BAND_CUTOFF = 0.33;
const float HIGHLIGHT_LIGHTNESS_PUSH = 0.4;
const float HIGHLIGHT_LIGHT_LIFT = 0.1;
const float SSS_RIM_DETECT_WIDTH = 0.05;
const float SSS_RIM_SATURATION_BOOST = 1.3;
const vec3 SSS_RIM_TINT = vec3(1.4, 0.7, 0.6);
const float SSS_RIM_SUBSURFACE_BOOST = 0.25;
const float METAL_LIGHT_TINT_AMOUNT = 0.3;

vec3 debug_color(int index) {
  vec3 palette[8] = vec3[8](
    vec3(0, 0, 0), vec3(1, 0, 0), vec3(0, 1, 0), vec3(0, 0, 1),
    vec3(1, 1, 0), vec3(1, 0, 1), vec3(0, 1, 1), vec3(1, 1, 1));
  return palette[index];
}

vec3 mix_oklab(vec3 a, vec3 b, float t) {
  vec3 a_lab = linear_srgb_to_oklab(max(a, vec3(0.0)));
  vec3 b_lab = linear_srgb_to_oklab(max(b, vec3(0.0)));
  return max(oklab_to_linear_srgb(mix(a_lab, b_lab, t)), vec3(0.0));
}

vec3 sss_rim_color(vec3 deep_color, vec3 default_color) {
  vec3 mid = mix_oklab(deep_color, default_color, 0.5) * SSS_RIM_TINT;
  vec3 lab = linear_srgb_to_oklab(max(mid, vec3(0.0)));
  vec3 lch = oklab_to_oklch(lab);
  lch.y = clamp_chroma_to_gamut(lch.x, lch.y * SSS_RIM_SATURATION_BOOST, lch.z, 1.0);
  lab = oklch_to_oklab(lch);
  return max(oklab_to_linear_srgb(lab), vec3(0.0));
}

float sss_nol_at(vec2 uv, vec3 light_dir_norm) {
  vec3 n = normalize(texture(tNormal, uv).rgb * 2.0 - 1.0);
  return dot(n, light_dir_norm);
}

vec3 tint_toward_light(vec3 color, vec3 light_color, float amount) {
  vec3 lch = oklab_to_oklch(linear_srgb_to_oklab(max(color, vec3(0.0))));
  vec3 light_lch = oklab_to_oklch(linear_srgb_to_oklab(max(light_color, vec3(0.0))));
  lch.y = mix(lch.y, light_lch.y, amount);
  lch.z = mix(lch.z, light_lch.z, amount);
  lch.y = clamp_chroma_to_gamut(lch.x, lch.y, lch.z, 1.0);
  return max(oklab_to_linear_srgb(oklch_to_oklab(lch)), vec3(0.0));
}

vec3 highlight_color(vec3 deep_color, vec3 default_color, vec3 light_color, float roughness) {
  float roughness_factor = 1.0 - clamp(roughness, 0.0, 1.0);
  float push = HIGHLIGHT_LIGHTNESS_PUSH * roughness_factor;
  float lift = HIGHLIGHT_LIGHT_LIFT * roughness_factor;
  vec3 deep_lab = linear_srgb_to_oklab(max(deep_color, vec3(0.0)));
  vec3 default_lab = linear_srgb_to_oklab(max(default_color, vec3(0.0)));
  vec3 light_lab = linear_srgb_to_oklab(max(light_color, vec3(0.0)));
  float pushed_l = default_lab.x + push * (default_lab.x - deep_lab.x);
  float lifted_l = pushed_l + lift * (light_lab.x - pushed_l);
  float tint_to_light = clamp(push, 0.0, 1.0);
  vec2 pushed_chroma = mix(default_lab.yz, light_lab.yz, tint_to_light);
  return max(oklab_to_linear_srgb(vec3(lifted_l, pushed_chroma)), vec3(0.0));
}

void main() {
  vec2 uv = vUv;
  ivec2 px = ivec2(gl_FragCoord.xy);
  vec4 obj = texelFetch(tObj, px, 0);
  bool is_terrain = length(obj.rgb) < 0.001;

  vec3 banded = vec3(0.0);
  if (!is_terrain) {
    float cast_shadow = obj.a;
    float cloud = 0.0;
    float ao = texelFetch(tAO, px, 0).r;
    float occlusion_shadow = cast_shadow * (1.0 - cloud * CLOUD_MAX_OPACITY) * ao;

    vec4 amb = texelFetch(tAmbient, px, 0);
    vec4 alb = texelFetch(tAlbedo, px, 0);
    vec4 nrm = texelFetch(tNormal, px, 0);
    vec3 deep_shadow_color = amb.rgb / max(ao, AO_DEBAKE_FLOOR);
    vec3 default_color = alb.rgb;
    bool is_metal = amb.a > 0.5;

    vec3 n = normalize(nrm.rgb * 2.0 - 1.0);
    float no_l = dot(n, normalize(-uKeyDir));

    float orientation_bias = is_metal ? METAL_ORIENTATION_CUTOFF_BIAS : ORIENTATION_CUTOFF_BIAS;
    bool in_orientation_shadow = no_l < orientation_bias || ao < AO_DEEP_THRESHOLD;

    float shadow_threshold = is_metal ? uMetalShadowThreshold : SHADOW_THRESHOLD;
    float deep_occlusion_threshold = shadow_threshold * (1.0 - METAL_OCCLUSION_SPLIT);
    bool in_occlusion_shadow = occlusion_shadow < shadow_threshold;
    bool in_deep_occlusion = is_metal && occlusion_shadow < deep_occlusion_threshold;

    float highlight_mask = nrm.a;
    int band;

    if (is_metal && no_l < METAL_SUPER_DARK_CUTOFF) {
      band = 0;
      banded = mix_oklab(default_color, deep_shadow_color, 1.25);
    } else if (in_orientation_shadow) {
      band = is_metal ? 1 : 0;
      banded = deep_shadow_color;
    } else if (in_deep_occlusion) {
      band = 2;
      banded = highlight_mask > HIGHLIGHT_THRESHOLD ? default_color
        : mix_oklab(deep_shadow_color, default_color, is_metal ? 0.33 : 0.66);
    } else if (in_occlusion_shadow) {
      band = is_metal ? 3 : 1;
      banded = highlight_mask > HIGHLIGHT_THRESHOLD ? default_color
        : mix_oklab(deep_shadow_color, default_color, 0.5);
    } else if (is_metal && no_l < METAL_NOL_BAND_CUTOFF) {
      band = 4;
      banded = mix_oklab(deep_shadow_color, default_color, 0.6);
    } else {
      band = is_metal ? 5 : 2;
      banded = default_color;
      if (highlight_mask > HIGHLIGHT_THRESHOLD) {
        band = is_metal ? 6 : 3;
        float roughness = alb.a;
        banded = highlight_color(deep_shadow_color, default_color, uKeyColor, roughness);
        if (is_metal) {
          float highlight_point_mask = texelFetch(tScene, px, 0).a;
          if (highlight_point_mask > HIGHLIGHT_THRESHOLD) {
            band = 7;
            banded = cube_face(uKeyColor);
          }
        }
      }
    }

    float subsurface = texelFetch(tScene, px, 0).a;
    float dist_to_edge = no_l - ORIENTATION_CUTOFF_BIAS;
    bool in_rim_band = false;
    if (!is_metal && abs(dist_to_edge) < SSS_RIM_DETECT_WIDTH) {
      vec2 grad = vec2(dFdx(dist_to_edge), dFdy(dist_to_edge));
      float grad_len = length(grad);
      if (grad_len > 1e-6) {
        vec3 light_dir_norm = normalize(-uKeyDir);
        vec2 size = vec2(textureSize(tNormal, 0));
        vec2 texel = 1.0 / size;
        vec2 rim_step = (grad / grad_len) * texel;
        float center_dist = abs(dist_to_edge);
        float fwd_dist = abs(sss_nol_at(uv + rim_step, light_dir_norm) - ORIENTATION_CUTOFF_BIAS);
        float back_dist = abs(sss_nol_at(uv - rim_step, light_dir_norm) - ORIENTATION_CUTOFF_BIAS);
        in_rim_band = center_dist <= fwd_dist && center_dist <= back_dist;
      }
    }
    if (in_rim_band) {
      float rim_amount = clamp(subsurface * SSS_RIM_SUBSURFACE_BOOST, 0.0, 1.0);
      banded = mix(banded, sss_rim_color(deep_shadow_color, default_color), rim_amount);
      band = 4;
    }

    if (is_metal) banded = tint_toward_light(banded, uKeyColor, METAL_LIGHT_TINT_AMOUNT);
    if (uDebug != 0) banded = debug_color(band);
  }

  // outline: a line around the silhouette of the whole model, nowhere else
  float line = 0.0;
  if (is_terrain && uOutline > 0.0) {
    ivec2 size = textureSize(tObj, 0);
    for (int i = 0; i < 12; i++) {
      float a = float(i) * 0.5235988;
      vec2 dir = vec2(cos(a), sin(a));
      for (int k = 1; k <= 2; k++) {
        ivec2 q = clamp(px + ivec2(round(dir * uOutline * (float(k) * 0.5))), ivec2(0), size - 1);
        if (length(texelFetch(tObj, q, 0).rgb) >= 0.001) line = 1.0;
      }
    }
  }
  // and where a shape stands in front of another (an arm over the body): a line on the farther
  // pixel, where the depth jumps
  if (!is_terrain && uOutline > 0.0) {
    ivec2 size = textureSize(tObj, 0);
    float d0 = texelFetch(tAO, px, 0).g;
    for (int i = 0; i < 8; i++) {
      float a = float(i) * 0.7853982;
      ivec2 q = clamp(px + ivec2(round(vec2(cos(a), sin(a)) * uOutline * 0.6)), ivec2(0), size - 1);
      if (length(texelFetch(tObj, q, 0).rgb) >= 0.001 && d0 - texelFetch(tAO, q, 0).g > uDepthEdge) line = 1.0;
    }
  }
  vec3 lit = srgb_encode(clamp(max(banded, vec3(0.0)) * uExposure, 0.0, 1.0));
  if (is_terrain) fragColor = line > 0.5 ? vec4(uOutlineColor, 1.0) : vec4(0.0);
  else fragColor = vec4(line > 0.5 ? uOutlineColor : lit, 1.0);
}`;

// ---- the driver -------------------------------------------------------------------

// the outline is a warm dark brown, in sRGB; its width is in CSS pixels
const OUTLINE_COLOR = [0.29, 0.2, 0.15];

export class CelRenderer {
  constructor(canvas, { pixelRatio = 2, shadowSize = 2048, outline = 2.2 } = {}) {
    this.renderer = new T.WebGLRenderer({ canvas, antialias: false, alpha: true, premultipliedAlpha: true });
    this.renderer.setPixelRatio(pixelRatio);
    this.scene = null;
    this.shadowRT = new T.WebGLRenderTarget(shadowSize, shadowSize, {
      minFilter: T.NearestFilter, magFilter: T.NearestFilter,
      depthTexture: new T.DepthTexture(shadowSize, shadowSize),
    });
    this.lightCam = new T.OrthographicCamera(-3.4, 3.4, 3.4, -3.4, 0.1, 30);
    this.depthMat = new T.MeshDepthMaterial({ side: T.DoubleSide });
    this.g = null;
    this.celMat = new T.ShaderMaterial({
      glslVersion: T.GLSL3,
      vertexShader: FULL_VERT,
      fragmentShader: CEL_FRAG,
      depthTest: false,
      uniforms: {
        tAlbedo: { value: null }, tAmbient: { value: null }, tNormal: { value: null },
        tObj: { value: null }, tScene: { value: null }, tAO: { value: null },
        uKeyColor: { value: KEY.color }, uKeyEv: { value: KEY.ev }, uKeyDir: { value: KEY.dir },
        uExposure: { value: KEY.exposure }, uMetalShadowThreshold: { value: 0.5 }, uDebug: { value: 0 },
        uOutline: { value: outline * pixelRatio }, uDepthEdge: { value: 0.3 }, uOutlineColor: { value: new T.Vector3(...OUTLINE_COLOR) },
      },
    });
    this.quad = new T.Mesh(new T.PlaneGeometry(2, 2), this.celMat);
    this.quad.frustumCulled = false;
    this.quadScene = new T.Scene();
    this.quadScene.add(this.quad);
    this.quadCam = new T.OrthographicCamera(-1, 1, 1, -1, 0, 1);
  }

  dispose() {
    this.g?.dispose();
    this.shadowRT.dispose();
    this.renderer.dispose();
  }

  setSize(w, h) {
    const r = this.renderer;
    r.setSize(w, h, false);
    const pw = Math.floor(w * r.getPixelRatio()), ph = Math.floor(h * r.getPixelRatio());
    if (this.g) this.g.dispose();
    this.g = new T.WebGLRenderTarget(pw, ph, {
      count: 6, type: T.HalfFloatType, minFilter: T.NearestFilter, magFilter: T.NearestFilter,
      depthBuffer: true,
    });
    const t = this.g.textures;
    const u = this.celMat.uniforms;
    u.tAlbedo.value = t[0]; u.tAmbient.value = t[1]; u.tNormal.value = t[2];
    u.tObj.value = t[3]; u.tScene.value = t[4]; u.tAO.value = t[5];
  }

  render(scene, camera, target = new T.Vector3(0, 2.1, 0)) {
    const r = this.renderer;
    // 1. the shadow map, from the key light
    this.lightCam.position.copy(target).addScaledVector(KEY.dir, -12);
    this.lightCam.lookAt(target);
    this.lightCam.updateMatrixWorld();
    shared.uLightSpace.value.multiplyMatrices(this.lightCam.projectionMatrix, this.lightCam.matrixWorldInverse);
    scene.overrideMaterial = this.depthMat;
    r.setRenderTarget(this.shadowRT);
    r.setClearColor(0x000000, 0);
    r.clear();
    r.render(scene, this.lightCam);
    scene.overrideMaterial = null;
    // the materials are shared by every renderer of the page: they read the map of this one
    shared.uShadowMap.value = this.shadowRT.depthTexture;
    shared.uShadowTexel.value.set(1 / this.shadowRT.width, 1 / this.shadowRT.height);
    // 2. the G-buffer
    r.setRenderTarget(this.g);
    r.setClearColor(0x000000, 0);
    r.clear();
    r.render(scene, camera);
    // 3. the cel pass
    r.setRenderTarget(null);
    r.setClearColor(0x000000, 0);
    r.clear();
    r.render(this.quadScene, this.quadCam);
  }
}
