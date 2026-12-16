#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (1100x640) com PIL.
Teal escuro: balões de chat à esquerda, medidor de volume à direita.
Números reais da demo (165 notificações/dia, bem-estar 33)."""
import os
from PIL import Image, ImageDraw, ImageFont
RAIZ=os.path.join(os.path.dirname(__file__),".."); L,A=1100,640
BALOES=[("chefe · Trabalho","@todos reunião adiantada","menção geral",False),
("vizinho · Condomínio","ALGUÉM VIU MEU PACOTE???","caixa alta",True),
("primo · Família · 02:17","acorda gente, olha esse vídeo","madrugada",False),
("ana · pessoal","te mando a senha=•••• do wifi","segredo exposto",True)]
CONVERSAS=[("Trabalho — geral",72,"saturada",(251,113,133)),("Condomínio",41,"atenção",(250,204,21)),
("Família",34,"atenção",(250,204,21)),("Ana (pessoal)",18,"moderada",(45,212,191)),
("Promoções da loja",0,"silenciada",(100,116,139))]
def fonte(t,b=False):
    nome="DejaVuSans-Bold.ttf" if b else "DejaVuSans.ttf"
    for pasta in ("/usr/share/fonts/truetype/dejavu/","/usr/share/fonts/"):
        if os.path.exists(pasta+nome): return ImageFont.truetype(pasta+nome,t)
    return ImageFont.load_default()
def cena(pulso):
    img=Image.new("RGB",(L,A),(4,37,42)); dr=ImageDraw.Draw(img,"RGBA")
    dr.ellipse([-220,-260,480,220],fill=(15,118,110,90)); dr.ellipse([760,-240,1280,240],fill=(19,78,74,120))
    dr.text((40,30),"ARA 243 · Chats Saudáveis",font=fonte(34,True),fill=(255,255,255))
    dr.text((42,74),"etiqueta · limites · bem-estar — 127.0.0.1:2430",font=fonte(17),fill=(153,229,221))
    # balões
    dr.rounded_rectangle([36,112,560,604],24,fill=(255,255,255,16),outline=(255,255,255,45))
    dr.text((64,132),"Etiqueta nas amostras",font=fonte(22,True),fill=(255,255,255)); y=176
    for autor,texto,motivo,direita in BALOES:
        x0=150 if direita else 64; x1=532 if direita else 446
        cor=(21,94,99) if direita else (17,94,89)
        dr.rounded_rectangle([x0,y,x1,y+88],20,fill=cor,outline=(45,212,191,110))
        dr.text((x0+18,y+12),autor,font=fonte(15,True),fill=(94,234,212))
        dr.text((x0+18,y+36),texto[:34],font=fonte(16),fill=(230,255,251))
        dr.rounded_rectangle([x0+18,y+60,x0+18+len(motivo)*9+18,y+82],11,fill=(251,113,133,45),outline=(251,113,133,140))
        dr.text((x0+28,y+63),motivo,font=fonte(13),fill=(254,205,211)); y+=104
    # medidor + conversas
    dr.rounded_rectangle([584,112,1064,604],24,fill=(255,255,255,16),outline=(255,255,255,45))
    dr.text((612,132),"Bem-estar",font=fonte(17,True),fill=(94,234,212))
    dr.text((610,158),"33",font=fonte(76,True),fill=(255,255,255))
    dr.text((716,206),"/100",font=fonte(26,True),fill=(94,234,212))
    dr.text((800,166),"165 notificações/dia",font=fonte(19,True),fill=(230,255,251))
    dr.text((800,194),"limite 60 · 275%",font=fonte(17),fill=(153,229,221))
    dr.rounded_rectangle([612,252,1036,270],9,fill=(255,255,255,30))
    dr.rounded_rectangle([612,252,612+int(424*(33+pulso)/100),270],9,fill=(45,212,191))
    y=300
    for nome,notif,nivel,cor in CONVERSAS:
        dr.text((612,y),nome,font=fonte(17,True),fill=(230,255,251))
        dr.rounded_rectangle([900,y,1036,y+28],14,fill=cor)
        dr.text((914,y+5),nivel,font=fonte(14,True),fill=(8,30,32))
        dr.rounded_rectangle([612,y+34,1036,y+46],6,fill=(255,255,255,28))
        if notif: dr.rounded_rectangle([612,y+34,612+min(424,int(424*notif/60)),y+46],6,fill=cor)
        dr.text((612,y+50),f"{notif} notificações/dia",font=fonte(14),fill=(153,229,221)); y+=86
    return img
def main():
    os.makedirs(os.path.join(RAIZ,"assets"),exist_ok=True)
    cena(0).save(os.path.join(RAIZ,"assets","print.png"))
    quadros=[cena(i%3) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ,"assets","demo.gif"),save_all=True,append_images=quadros[1:],duration=150,loop=0)
    print("print.png e demo.gif gerados (1100x640, 12 quadros)")
if __name__=="__main__": main()
