// Vertex shader for TTF_GPUAtlasDrawSequence glyph geometry: unlike quad.vert,
// positions come directly from a real vertex buffer (already placed in pixel
// space on the CPU side, per glyph run) rather than being generated from a
// per-draw rect uniform - only the screen size is needed here, for the same
// pixel-to-NDC conversion quad.vert does.
cbuffer UBO : register(b0, space1)
{
    float4 Screen; // xy = screen size in pixels, zw unused
};

struct Input
{
    float2 Position : TEXCOORD0;
    float2 TexCoord : TEXCOORD1;
};

struct Output
{
    float2 TexCoord : TEXCOORD0;
    float4 Position : SV_Position;
};

Output main(Input input)
{
    Output output;
    output.TexCoord = input.TexCoord;

    float2 ndc = (input.Position / Screen.xy) * 2.0f - 1.0f;
    ndc.y = -ndc.y; // pixel space is Y-down, NDC is Y-up

    output.Position = float4(ndc, 0.0f, 1.0f);
    return output;
}
