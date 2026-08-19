// Samples an SDL_ttf glyph atlas (RGB=white, A=coverage for the common
// alpha-mask case) and tints it by Color - this is what turns Box.TextColor
// into an actual rendered color. TTF_GetGPUTextDrawData supplies no
// vertex/uniform color of its own (see its own doc comment), so the
// caller is expected to apply one; unlike tex.frag.hlsl (reused for plain
// images, which must never be recolored), text needs its own shader for
// this tint multiply.
Texture2D<float4> Texture : register(t0, space2);
SamplerState Sampler : register(s0, space2);

cbuffer UBO : register(b0, space3)
{
    float4 Color;
};

float4 main(float2 TexCoord : TEXCOORD0) : SV_Target0
{
    float4 sampled = Texture.Sample(Sampler, TexCoord);
    return sampled * Color;
}
