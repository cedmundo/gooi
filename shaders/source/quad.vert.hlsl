// Shared vertex shader for box (flat-fill) and image quads: generates a unit
// quad from SV_VertexID (no vertex/index buffer needed) and places it in NDC
// from a pixel-space rect + screen size pushed as a per-draw uniform.
cbuffer UBO : register(b0, space1)
{
    float4 Rect : packoffset(c0);   // xy = position, zw = size, in pixels
    float4 Screen : packoffset(c1); // xy = screen size in pixels, zw unused
};

struct Output
{
    float2 TexCoord : TEXCOORD0;
    float4 Position : SV_Position;
};

Output main(uint vertexID : SV_VertexID)
{
    float2 corners[4] =
    {
        float2(0.0f, 0.0f),
        float2(1.0f, 0.0f),
        float2(0.0f, 1.0f),
        float2(1.0f, 1.0f),
    };
    uint order[6] = { 0, 1, 2, 2, 1, 3 };
    float2 corner = corners[order[vertexID]];

    Output output;
    output.TexCoord = corner;

    float2 pixelPos = Rect.xy + corner * Rect.zw;
    float2 ndc = (pixelPos / Screen.xy) * 2.0f - 1.0f;
    ndc.y = -ndc.y; // pixel space is Y-down, NDC is Y-up

    output.Position = float4(ndc, 0.0f, 1.0f);
    return output;
}
