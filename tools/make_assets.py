#!/usr/bin/env python3
"""Gera assets/logo.svg, assets/print.png e assets/demo.gif do ARA 168.

Cena fiel à UI real: azul profundo, cartões de vidro, neon azul, árvore de
causas dos 5 porquês como herói, números grandes e Ishikawa 6M ao lado.
O GIF revela os elos da cadeia um a um até a causa-raiz acender.
"""
import os
import textwrap

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(RAIZ, "assets")
LARG, ALT = 1280, 800

FUNDO_A = (3, 13, 36)
FUNDO_B = (10, 42, 94)
VIDRO = (16, 52, 110)
BORDA = (56, 130, 200)
TEXTO = (224, 242, 254)
SUAVE = (147, 197, 253)
NEON = (56, 189, 248)
AZUL = (37, 99, 235)

ELOS = [
    "Os pedidos saem do estoque no fim do dia, já sem janela de coleta",
    "A separação só começa quando o lote do dia fecha, às 16h",
    "Não existe onda de separação ao meio-dia nem prioridade por prazo",
    "O processo foi desenhado para 20 pedidos/dia; hoje são 200",
    "Ninguém revisou o fluxo desde que o volume ×10",
]
CATEGORIAS = [("Método", 2), ("Máquina", 1), ("Mão de obra", 2),
              ("Material", 1), ("Medida", 1), ("Meio ambiente", 1)]
RANKING = [("+8", "Onda de separação ao meio-dia", "fazer agora"),
           ("+7", "Medir horário de saída", "fazer agora"),
           ("+6", "Segunda coleta diária", "planejar")]


def fonte(tamanho, negrito=False):
    nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    return ImageFont.truetype(f"/usr/share/fonts/truetype/dejavu/{nome}", tamanho)


def fundo():
    img = Image.new("RGB", (LARG, ALT), FUNDO_A)
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(ALT):
        t = y / ALT
        cor = tuple(int(FUNDO_A[i] + (FUNDO_B[i] - FUNDO_A[i]) * t) for i in range(3))
        d.line([(0, y), (LARG, y)], fill=cor)
    d.ellipse([-260, -300, 520, 300], fill=(11, 59, 143, 90))
    d.ellipse([900, -220, 1500, 340], fill=(7, 48, 110, 90))
    return img


def cartao(d, caixa, raio=22):
    d.rounded_rectangle(caixa, radius=raio, fill=VIDRO + (165,),
                        outline=BORDA + (170,), width=2)


def pilula(d, x, y, texto, ativa=False):
    f = fonte(17, ativa)
    larg = int(d.textlength(texto, font=f)) + 30
    cor = AZUL if ativa else (13, 45, 96)
    d.rounded_rectangle([x, y, x + larg, y + 36], radius=18,
                        fill=cor + (235,), outline=NEON + (200,), width=2)
    d.text((x + 15, y + 8), texto, font=f, fill=TEXTO)
    return x + larg + 10


def cena(elos_visiveis=5, destaque_raiz=True):
    img = fundo()
    d = ImageDraw.Draw(img, "RGBA")
    # Cabeçalho
    d.rounded_rectangle([36, 30, 100, 94], radius=17, fill=AZUL + (255,),
                        outline=NEON + (255,), width=2)
    d.text((68, 62), "168", font=fonte(23, True), fill=TEXTO, anchor="mm")
    d.text((118, 36), "ARA 168 · Resolução de Problemas", font=fonte(29, True), fill=TEXTO)
    d.text((118, 72), "Do sintoma à causa-raiz — 5 porquês, Ishikawa 6M e plano priorizado",
           font=fonte(16), fill=SUAVE)
    x = 760
    for rotulo in ["Árvore de causas", "Ishikawa 6M", "Plano"]:
        x = pilula(d, x, 42, rotulo, ativa=(rotulo == "Árvore de causas"))

    # Herói: árvore de causas
    cartao(d, [36, 116, 716, 764])
    d.text((64, 138), "Pedidos chegando atrasados", font=fonte(23, True), fill=TEXTO)
    d.text((64, 170), "Problema: 3 em cada 10 pedidos chegam depois do prazo",
           font=fonte(16), fill=SUAVE)
    d.line([(104, 224), (104, 716)], fill=NEON + (255,), width=5)
    for i, elo in enumerate(ELOS):
        y = 212 + i * 106
        visivel = i < elos_visiveis
        alfa = 255 if visivel else 46
        raiz = i == 4 and destaque_raiz and visivel
        d.ellipse([80, y, 128, y + 48], fill=(2, 132, 199, alfa),
                   outline=(186, 230, 253, alfa), width=3)
        d.text((104, y + 24), str(i + 1), font=fonte(20, True),
               fill=TEXTO + (alfa,), anchor="mm")
        x0 = 146 + (36 if i % 2 else 0)
        preench = (14, 90, 160, 220) if raiz else (8, 47, 102, 200)
        d.rounded_rectangle([x0, y - 6, 688, y + 84], radius=16,
                            fill=preench[:3] + (preench[3] if visivel else 40,),
                            outline=(NEON if raiz else BORDA) + (alfa,),
                            width=3 if raiz else 2)
        d.text((x0 + 16, y + 4), "POR QUÊ?", font=fonte(12, True),
               fill=NEON + (alfa,))
        linhas = textwrap.wrap(elo, width=52)[:2]
        for j, linha in enumerate(linhas):
            d.text((x0 + 16, y + 24 + j * 21), linha, font=fonte(16),
                   fill=TEXTO + (alfa,))
        if raiz:
            d.rounded_rectangle([x0 + 16, y + 58, x0 + 236, y + 80], radius=11,
                                fill=(2, 132, 199, 255))
            d.text((x0 + 28, y + 61), "CAUSA-RAIZ · 5/5", font=fonte(12, True), fill=TEXTO)

    # Números grandes
    cartao(d, [740, 116, 1244, 300])
    d.text((768, 134), "Raio-X da análise", font=fonte(20, True), fill=TEXTO)
    for i, (valor, rotulo) in enumerate([("90", "maturidade /100"),
                                         ("8", "causas no 6M"),
                                         ("100%", "cobertura 6M")]):
        x0 = 768 + i * 158
        d.rounded_rectangle([x0, 172, x0 + 144, 272], radius=17,
                            fill=(8, 47, 102, 210), outline=BORDA + (170,), width=2)
        d.text((x0 + 72, 196), valor, font=fonte(40, True), fill=NEON, anchor="ma")
        d.text((x0 + 72, 244), rotulo, font=fonte(13), fill=SUAVE, anchor="ma")

    # Ishikawa 6M
    cartao(d, [740, 320, 1244, 540])
    d.text((768, 338), "Ishikawa simplificado · 6M", font=fonte(20, True), fill=TEXTO)
    d.text((768, 366), "dominante: Método", font=fonte(15), fill=SUAVE)
    x, y = 768, 398
    for nome, total in CATEGORIAS:
        texto = f"{nome} · {total}"
        larg = int(d.textlength(texto, font=fonte(16, nome == "Método"))) + 30
        if x + larg > 1220:
            x, y = 768, y + 48
        x = pilula(d, x, y, texto, ativa=(nome == "Método"))
    d.line([(768, 512), (1216, 512)], fill=NEON + (255,), width=5)
    d.polygon([(1216, 502), (1236, 512), (1216, 522)], fill=NEON + (255,))

    # Ranking
    cartao(d, [740, 560, 1244, 764])
    d.text((768, 578), "Priorização impacto × esforço", font=fonte(20, True), fill=TEXTO)
    for i, (pontos, acao, quadrante) in enumerate(RANKING):
        y = 622 + i * 46
        d.text((768, y), pontos, font=fonte(20, True), fill=NEON)
        d.text((826, y + 2), acao, font=fonte(16), fill=TEXTO)
        pilula(d, 1086, y - 4, quadrante, ativa=(quadrante == "fazer agora"))
    return img


LOGO = """<svg xmlns="http://www.w3.org/2000/svg" width="240" height="240" viewBox="0 0 240 240" role="img" aria-label="Logo ARA 168 — árvore de causas">
<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#0ea5e9"/><stop offset="1" stop-color="#1d4ed8"/></linearGradient></defs>
<rect x="8" y="8" width="224" height="224" rx="48" fill="#04122e" stroke="#38bdf8" stroke-width="3"/>
<path d="M120 196 V70" stroke="url(#g)" stroke-width="9" stroke-linecap="round"/>
<path d="M120 150 C90 140 74 122 70 96 M120 122 C150 112 166 94 170 68 M120 96 C98 88 86 74 84 54" fill="none" stroke="#38bdf8" stroke-width="7" stroke-linecap="round"/>
<circle cx="70" cy="88" r="15" fill="#082a57" stroke="#7dd3fc" stroke-width="4"/>
<circle cx="170" cy="60" r="15" fill="#082a57" stroke="#7dd3fc" stroke-width="4"/>
<circle cx="84" cy="46" r="13" fill="#082a57" stroke="#7dd3fc" stroke-width="4"/>
<circle cx="120" cy="196" r="19" fill="url(#g)" stroke="#bae6fd" stroke-width="4"/>
<text x="120" y="203" text-anchor="middle" font-family="Verdana,sans-serif" font-size="16" font-weight="bold" fill="#f0f9ff">5?</text>
</svg>
"""


def main():
    os.makedirs(ASSETS, exist_ok=True)
    with open(os.path.join(ASSETS, "logo.svg"), "w", encoding="utf-8") as f:
        f.write(LOGO)
    cena().save(os.path.join(ASSETS, "print.png"))
    quadros = [cena(elos_visiveis=n, destaque_raiz=False) for n in range(1, 6)]
    quadros += [cena(elos_visiveis=5, destaque_raiz=True)] * 3
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=650, loop=0)
    print("assets gerados: logo.svg, print.png, demo.gif")


if __name__ == "__main__":
    main()
