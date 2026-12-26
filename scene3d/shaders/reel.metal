#include <metal_stdlib>
using namespace metal;

struct Uniforms {
    float4x4 viewProjection, lightProjection;
    float4 eye, sun, background, params;
    float4 sunlight, ambient, settings, reserved;
    float4 lights[8];
};

struct Surface {
    float4 clip [[position]];
    float3 world, normal;
    float3 color [[flat]];
    float material [[flat]];
    float2 uv;
    float4 finish [[flat]];
    float2 wrap [[flat]];
    float4 maps [[flat]], sampling [[flat]];
};

float hashCell(float2 cell) {
    float3 p = fract(cell.xyx * float3(.1031, .1030, .0973));
    p += dot(p, p.yzx + 33.33);
    return fract((p.x + p.y) * p.z);
}

float noise2(float2 uv) {
    float2 i = floor(uv), f = fract(uv);
    f = f * f * (3 - 2 * f);
    return mix(mix(hashCell(i), hashCell(i + float2(1, 0)), f.x),
               mix(hashCell(i + float2(0, 1)), hashCell(i + 1), f.x), f.y);
}

struct Sky {
    float4 clip [[position]];
    float3 ray;
};

vertex Sky rm_sky_vertex(uint id [[vertex_id]], constant Uniforms &u [[buffer(1)]]) {
    float2 ndc = float2(id == 1 ? 3 : -1, id == 2 ? 3 : -1);
    float4x4 rows = transpose(u.viewProjection);
    float2 uv = ndc * u.params.y * float2(u.params.z, 1);
    float3 ray = rows[3].xyz + uv.x * normalize(rows[0].xyz) + uv.y * normalize(rows[1].xyz);
    return {float4(ndc, 1, 1), ray};
}

fragment float4 rm_sky_fragment(Sky in [[stage_in]], constant Uniforms &u [[buffer(1)]]) {
    float3 d = normalize(in.ray);
    float3 bg = u.background.rgb;
    float daylight = smoothstep(.06f, .38f, bg.b - bg.r) * smoothstep(.4f, .85f, bg.b);
    if (daylight == 0) return float4(bg, 1);
    float h = saturate(d.y);
    float3 horizon = mix(bg, float3(.99, .91, .82), .61f);
    float3 zenith = bg * float3(.23, .68, .92);
    float3 sky = mix(horizon, zenith, 1 - exp(-3.6f * h));
    sky += .20f * pow(saturate(dot(d, u.sun.xyz)), 9.f);
    if (h <= .02f) return float4(mix(bg, sky, daylight), 1);
    // Project wisps onto a distant plane so they stay fixed during camera turns.
    float2 p = d.xz / (.17f + h) * float2(2, 4);
    float cloud = .51f * noise2(p) + .27f * noise2(p * 2.13f) +
                  .15f * noise2(p * 4.35f) + .07f * noise2(p * 9.1f);
    sky = mix(sky, float3(1), .55f * smoothstep(.54f, .84f, cloud) * smoothstep(.02f, .28f, h));
    return float4(mix(bg, sky, daylight), 1);
}

// Nine bilinear comparison taps approximate a separable 5x5 tent.
float sunlight(depth2d<float> map, constant Uniforms &u, float3 p, float3 n, float nl) {
    if (u.params.x <= 0 || nl <= 0) return 1;
    constexpr sampler s(coord::normalized, address::clamp_to_edge, filter::linear, compare_func::less_equal);
    float size = float(map.get_width());
    float texel = u.params.x / size;
    float3 offset = n * (1.55f * sqrt(saturate(1 - nl * nl))) + .24f * u.sun.xyz;
    float4 clip = u.lightProjection * float4(p + texel * offset, 1);
    float3 q = clip.xyz / clip.w;
    float edge = 1 - max(abs(q.x), abs(q.y));
    if (edge <= 0 || q.z <= 0 || q.z >= 1) return 1;
    float2 uv = q.xy * float2(.5, -.5) + .5f;
    float2 center = floor(uv * size + .5f);
    float2 f = uv * size + .5f - center;
    float2 w0 = 4 - 3 * f, w2 = 1 + 3 * f;
    float2 a = (3 - 2 * f) / w0 - 2;
    float2 b = (3 + f) / 7;
    float2 c = f / w2 + 2;
    float3 x = (center.x - .5f + float3(a.x, b.x, c.x)) / size;
    float3 y = (center.y - .5f + float3(a.y, b.y, c.y)) / size;
    float3 wx(w0.x, 7, w2.x), wy(w0.y, 7, w2.y);
    float light = 0;
    for (int i = 0; i < 3; i++)
        for (int j = 0; j < 3; j++)
            light += wx[i] * wy[j] * map.sample_compare(s, float2(x[i], y[j]), q.z);
    return mix(1.f, light / 144, smoothstep(0.f, .045f, edge));
}

float3 decodeSRGB(float3 c) {
    return select(pow((c + .055f) / 1.055f, float3(2.4f)), c / 12.92f, c <= .04045f);
}

float3 encodeSRGB(float3 c) {
    return select(1.055f * pow(c, float3(1.f / 2.4f)) - .055f, 12.92f * c, c <= .0031308f);
}

// Planar projection in metres. Fade each frequency before it becomes subpixel.
float3 finishColor(float3 color, float3 p, float3 n, int material, float footprint) {
    if (material == 0) return color;
    float3 axis = abs(n);
    float2 uv = axis.y > max(axis.x, axis.z) ? p.xz :
                (axis.x > axis.z ? p.zy : p.xy);
    float broad = noise2(uv * 3.7f) - .5f;
    // Skip whole noise octaves only once their antialias weights reach zero.
    float grit = 0, wear = 0;
    if (footprint < .018f)
        grit = (noise2(uv * 86) - .5f) * (1 - smoothstep(.004f, .018f, footprint));
    if (footprint < .07f)
        wear = (noise2(uv * 21) - .5f) * (1 - smoothstep(.018f, .07f, footprint));
    float value = .14f * broad + .23f * wear + .32f * grit;
    if ((material == 1 || material == 4) && footprint < .085f) {
        bool clay = material == 4;
        float2 unit = clay ? float2(.14, .22) : float2(.246, .081);
        float2 grid = uv / unit;
        if (!clay) grid.x += fract(floor(grid.y) * .5f);
        float variation = hashCell(floor(grid)) - .5f;
        float2 dist = (.5f - abs(fract(grid) - .5f)) * unit;
        float joint = min(dist.x, dist.y);
        float aa = max(.0005f, .5f * footprint);
        float seam = 1 - smoothstep(.003f - aa, .003f + aa, joint);
        float visibility = 1 - smoothstep(.018f, .085f, footprint);
        value += visibility * (.38f * variation - .32f * seam);
        if (clay) value += visibility * .12f * cos(6.283185f * grid.x);
        else color = mix(color, float3(.25, .19, .14), visibility * seam * .28f);
    } else if (material == 2 && footprint < .026f) {
        float grain = noise2(float2(uv.x * 61 + 2 * broad, uv.y * 2)) - .5f;
        value += .44f * grain * (1 - smoothstep(.007f, .026f, footprint));
    } else if (material == 5 || material == 6) {
        value *= .45f;
    }
    return color * (1 + value);
}

float wrapUV(float v, float mode) {
    if (mode == 1) return saturate(v);
    return mode == 2 ? 1-abs(fract(v*.5f)*2-1) : fract(v);
}

// glTF data textures are linear. Preserve gradients at seams and use the
// sampler's own wrap settings independently of the base color.
float3 dataMap(texture2d_array<float> images, float id, float mode, float2 uv) {
    constexpr sampler tiled(address::repeat, filter::linear, mip_filter::linear);
    constexpr sampler clamped(address::clamp_to_edge, filter::linear, mip_filter::linear);
    if (mode == 0) return images.sample(tiled, uv, uint(id)-1).rgb;
    float2 mapped(wrapUV(uv.x, float(uint(mode)&3)), wrapUV(uv.y, floor(mode*.25f)));
    return images.sample(clamped, mapped, uint(id)-1, gradient2d(dfdx(uv),dfdy(uv))).rgb;
}

fragment float4 rm_fragment(Surface in [[stage_in]], constant Uniforms &u [[buffer(1)]],
                            depth2d<float> map [[texture(0)]], texture2d_array<float> images [[texture(1)]]) {
    float3 p = in.world;
    float3 dx = dfdx(p), dy = dfdy(p);
    float footprint = sqrt(max(dot(dx,dx), dot(dy,dy)));
    float3 eyeDelta = u.eye.xyz - p;
    float invDistance = rsqrt(max(dot(eyeDelta, eyeDelta), 1.e-20f));
    float3 v = eyeDelta * invDistance;
    float3 l = u.sun.xyz;
    float3 n = normalize(dot(in.normal, in.normal) > 1e-8f ? in.normal : cross(dx, dy));
    if (dot(n, v) < 0) n = -n;
    bool openPBR = in.material < 0;
    int material = int(openPBR ? -1.f - in.material : in.material);
    float3 base = finishColor(in.color, p, n, material, footprint);
    int layer = int(in.finish.w);
    if (layer >= 0) {
        constexpr sampler tiled(address::repeat, filter::linear, mip_filter::linear);
        constexpr sampler clamped(address::clamp_to_edge, filter::linear, mip_filter::linear);
        float2 uv = in.uv;
        float2 mapped(wrapUV(uv.x,in.wrap.x),wrapUV(uv.y,in.wrap.y));
        float3 texel = all(in.wrap==0) ? images.sample(tiled,uv,uint(layer)).rgb :
            images.sample(clamped,mapped,uint(layer),gradient2d(dfdx(uv),dfdy(uv))).rgb;
        base *= openPBR ? decodeSRGB(texel) : pow(texel,float3(2.2));
    } else if (layer <= -2) {
        float2 cell = in.uv * float2(8,6);
        float index = floor(cell.y) + (layer == -2 ? floor(cell.x) : 0);
        float2 coverage = fwidth(cell);
        base *= mix(fract(index*.5f) > .1f ? .32f : 1.f,.66f,smoothstep(.3f,1.f,max(coverage.x,coverage.y)));
    }
    if (in.maps.y > 0) {
        // Derive the tangent frame from world-space gradients. Keep the
        // orientation of mirrored islands and ignore degenerate UV triangles.
        float2 du = dfdx(in.uv), dv = dfdy(in.uv);
        float det = du.x*dv.y - du.y*dv.x;
        float3 t = (dx*dv.y - dy*du.y)*sign(det);
        t -= n * dot(t,n);
        float3 b = (dy*du.x - dx*dv.x)*sign(det);
        float3 local = dataMap(images,in.maps.y,in.sampling.y,in.uv)*2-1;
        local.xy *= in.maps.w;
        if (dot(t,t) > 1e-24f && dot(local,local) > 1e-12f) {
            t = normalize(t);
            float3 bitangent = cross(n,t);
            if (dot(bitangent,b) < 0) bitangent = -bitangent;
            n = normalize(t*local.x + bitangent*local.y + n*local.z);
        }
    }
    float ao = 1;
    if (in.maps.z > 0) ao = mix(1.f,dataMap(images,in.maps.z,in.sampling.z,in.uv).r,in.sampling.w);
    float nl = saturate(dot(n, l));
    float sun = sunlight(map, u, p, n, nl);
    float3 sky = mix(float3(.146, .092, .065), float3(.38, .425, .52), saturate(.5f + .5f * n.y));
    float3 direct = float3(1.19, 1.04, .88) * sun * nl;

    direct *= pow(u.sunlight.rgb,float3(2.2)) * u.sunlight.w;
    // Warm ground bounce on timber soffits, scaled by the scene ambient light.
    if (material == 2) sky += float3(.195, .142, .104) * saturate(.68f - .55f*n.y);
    sky *= pow(u.ambient.rgb,float3(2.2)) * u.ambient.w * ao;

    // GGX with Schlick Fresnel and correlated Smith visibility.
    bool gold = material == 5;
    float roughness = gold ? .46f : (material == 2 ? .58f : .79f);
    float metal = in.finish.x < 0 ? float(gold) : in.finish.x;
    if (in.finish.y >= 0) roughness = clamp(in.finish.y,.08f,1.f);
    if (in.maps.x > 0) {
        float3 mr = dataMap(images,in.maps.x,in.sampling.x,in.uv);
        metal *= mr.b;
        roughness = max(.08f,roughness * mr.g);
    }
    float alpha = roughness * roughness;
    float a2 = alpha * alpha;
    float nv = max(.001f, dot(n, v));
    float3 f0 = mix(float3(openPBR ? .04f : .032f),base,metal);
    float3 diffuse = base * (openPBR ? .96f * (1 - metal) : 1 - .68f*metal);
    float3 rgb = diffuse * (sky + direct);
    // Reflected sky still needs Fresnel in shadow. Dielectrics can skip it.
    if (sun * nl > 0 || metal > 0) {
        float3 h = normalize(l + v);
        float3 fresnel = mix(f0, float3(1), pow(1 - saturate(dot(v, h)), 5.f));
        if (sun * nl > 0) {
            float nh = saturate(dot(n, h));
            float denom = nh * nh * (a2 - 1) + 1;
            float distribution = a2 / (denom * denom);
            float visibility = .5f / max(.001f, nl * sqrt(nv * nv * (1 - a2) + a2) +
                                               nv * sqrt(nl * nl * (1 - a2) + a2));
            rgb += direct * distribution * visibility * fresnel;
        }
        if (metal > 0) {
            float reflected = smoothstep(-.22f, .42f, reflect(-v, n).y);
            rgb += metal * u.ambient.w * ao * fresnel * mix(float3(.22, .15, .09), float3(.89, .93, 1.05), reflected) * (.65f + .35f * sun);
        }
    }

    // Point sources use inverse square falloff with a smooth finite radius.
    for (int i=0; i<min(4,int(u.settings.y)); ++i) {
        float4 source = u.lights[i*2], tint = u.lights[i*2+1];
        float3 delta = source.xyz - p;
        float dist2 = max(dot(delta,delta),.0001f);
        float fade = saturate(1-dist2/(source.w*source.w));
        float3 ld = delta * rsqrt(dist2);
        float cosine = saturate(dot(n,ld));
        if (cosine*fade <= 0) continue;
        float3 halfway = normalize(v+ld);
        float nh2 = saturate(dot(n,halfway));
        float den = nh2*nh2*(a2-1)+1;
        float vis = .5f/max(.001f,cosine*sqrt(nv*nv*(1-a2)+a2)+nv*sqrt(cosine*cosine*(1-a2)+a2));
        float3 f = mix(f0,float3(1),pow(1-saturate(dot(v,halfway)),5.f));
        float3 power = pow(tint.xyz,float3(2.2)) * (tint.w*fade*fade*cosine/max(.04f,dist2));
        rgb += power * (diffuse + f*vis*a2/(den*den));
    }
    rgb = (rgb + base*in.finish.z) * u.settings.x;
    // Compress highlights by peak channel to preserve hue.
    float peak = max(rgb.r, max(rgb.g, rgb.b));
    if (peak > .68f) rgb *= (1 - .32f / (1 + (peak - .68f) / .32f)) / peak;
    float3 encoded = openPBR ? encodeSRGB(saturate(rgb)) : pow(saturate(rgb), float3(1.f / 2.2f));
    float distanceM = 1.f / invDistance;
    float haze = 1 - exp(-.0027f * max(0.f, distanceM - 7));
    float3 air = mix(u.background.rgb, float3(.94, .85, .78), .55f);
    return float4(mix(encoded, air, haze), 1);
}

// Filter along high-contrast edges after MSAA resolves thin geometry. Reject
// samples outside the local luminance range to keep lettering and trim sharp.
kernel void rm_filter(texture2d<half, access::sample> src [[texture(0)]],
                      texture2d<half, access::write> dst [[texture(1)]],
                      uint2 id [[thread_position_in_grid]]) {
    if (id.x >= src.get_width() || id.y >= src.get_height()) return;
    constexpr sampler smp(coord::pixel, address::clamp_to_edge, filter::linear);
    float2 p = float2(id) + .5f;
    half3 lum(.299h,.587h,.114h);
    half3 c = src.sample(smp,p).rgb;
    half y = dot(c,lum);
    half a = dot(src.sample(smp,p+float2(-1,-1)).rgb,lum);
    half b = dot(src.sample(smp,p+float2(1,-1)).rgb,lum);
    half d = dot(src.sample(smp,p+float2(-1,1)).rgb,lum);
    half e = dot(src.sample(smp,p+float2(1,1)).rgb,lum);
    half lo = min(min(a,b),min(d,e)), hi = max(max(a,b),max(d,e));
    half contrast = max(hi,y)-min(lo,y);
    if (contrast > max(.06h, .16h*hi)) {
        float2 tangent = float2(a+b-d-e, b+e-a-d);
        tangent *= 1.35f/max(.125f,length(tangent));
        half3 inner = .5h*(src.sample(smp,p+tangent*.33f).rgb+src.sample(smp,p-tangent*.33f).rgb);
        half3 outer = .5h*(src.sample(smp,p+tangent).rgb+src.sample(smp,p-tangent).rgb);
        half yo = dot(outer,lum);
        half3 edge = (yo<lo || yo>hi) ? inner : mix(inner,outer,.42h);
        c = mix(c,edge,.78h);
    }
    dst.write(half4(c,1),id);
}

// Local geometry is shared across a batch. The fourth lane of each position
// row carries translation. Separate normal rows preserve nonuniform scaling.
struct LocalVertex { packed_float3 position, normal; float2 uv; };
struct Instance { float4 x,y,z,nx,ny,nz,paint,finish,mapping,maps,sampling; };

float3 instancePosition(device const Instance &obj, float3 local) {
    float4 p = float4(local,1);
    return float3(dot(obj.x,p),dot(obj.y,p),dot(obj.z,p));
}

vertex Surface rm_instance_vertex(uint id [[vertex_id]], uint i [[instance_id]],
                    device const LocalVertex *mesh [[buffer(0)]],
                    constant Uniforms &u [[buffer(1)]],
                    device const Instance *objects [[buffer(2)]]) {
    device const Instance &obj = objects[i];
    float3 p = instancePosition(obj,mesh[id].position);
    float3 n = mesh[id].normal;
    n = float3(dot(obj.nx.xyz,n),dot(obj.ny.xyz,n),dot(obj.nz.xyz,n));
    n *= rsqrt(max(1.e-30f,dot(n,n)));
    float3 color = obj.paint.a < 0 ? decodeSRGB(saturate(obj.paint.rgb)) : pow(saturate(obj.paint.rgb), float3(2.2));
    return {u.viewProjection * float4(p,1), p, n, color, obj.paint.a, mesh[id].uv * obj.mapping.xy, obj.finish, obj.mapping.zw, obj.maps, obj.sampling};
}

vertex float4 rm_instance_shadow(uint id [[vertex_id]], uint i [[instance_id]],
                    device const LocalVertex *mesh [[buffer(0)]],
                    constant Uniforms &u [[buffer(1)]],
                    device const Instance *objects [[buffer(2)]]) {
    float3 p = instancePosition(objects[i],mesh[id].position);
    return u.lightProjection * float4(p,1);
}

// Each batch owns a disjoint range of the compacted instance buffer. A
// SIMD-group prefix sum preserves draw order even for coplanar surfaces.
struct MeshBounds { float4 center, extent; };
struct DrawArgs { uint indexCount, instanceCount, indexStart; int baseVertex; uint baseInstance; };

bool rm_visible(device const Instance &obj, MeshBounds box, float4x4 vp) {
    float4 center = float4(instancePosition(obj, box.center.xyz), 1);
    float3x3 rows(abs(obj.x.xyz), abs(obj.y.xyz), abs(obj.z.xyz));
    float4 radius = float4(box.extent.xyz * rows, 0);
    // Include cancellation error when a large translation nearly cancels
    // the local center, and when projecting coordinates far from the origin.
    float4 scale = float4(abs(box.center.xyz) * rows +
                          abs(float3(obj.x.w, obj.y.w, obj.z.w)), 1) + radius;
    float4x4 p = transpose(vp);
    // Metal clips x,y to [-w,w] and z to [0,w].
    for (uint i = 0; i < 3; ++i) {
        float tolerance = 2.e-5f * (1 + dot(abs(p[3]) + abs(p[i]), scale));
        float4 lo = i == 2 ? p[2] : p[3] + p[i];
        float4 hi = p[3] - p[i];
        if (dot(lo,center) + dot(abs(lo),radius) < -tolerance ||
            dot(hi,center) + dot(abs(hi),radius) < -tolerance) return false;
    }
    return true;
}

kernel void rm_visibility(device const uint4 *batches [[buffer(0)]],
                          device const MeshBounds *bounds [[buffer(1)]],
                          device const Instance *src [[buffer(2)]],
                          device Instance *dst [[buffer(3)]],
                          device DrawArgs *args [[buffer(4)]],
                          constant Uniforms &u [[buffer(5)]],
                          uint group [[threadgroup_position_in_grid]],
                          uint lane [[thread_index_in_simdgroup]],
                          uint width [[threads_per_simdgroup]]) {
    uint4 b = batches[group];
    uint count = 0;
    for (uint j = 0; j < b.w; j += width) {
        uint idx = b.z + j + lane;
        uint keep = j + lane < b.w && rm_visible(src[idx], bounds[group], u.viewProjection);
        uint offset = simd_prefix_exclusive_sum(keep);
        if (keep) dst[b.z + count + offset] = src[idx];
        count += simd_sum(keep);
    }
    if (!lane) args[group] = DrawArgs{b.y, count, b.x, 0, b.z};
}
