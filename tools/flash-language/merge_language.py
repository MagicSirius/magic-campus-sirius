#!/usr/bin/env python3
"""Overlay the supplied PT-BR localization onto the current FFDec-exported class."""
from pathlib import Path
import argparse, collections, json, re

ANTI = {
0:["Tempo restante permitido para jogar"],
1:["Confirmar agora"],
2:["Já confirmei"],
3:["Atualizar as informações do documento de identidade","Clique no botão Alterar para atualizar seus dados pessoais"],
4:["Verificação concluída; desativar o limite de 5 horas de jogo"],
5:["Verificação realizada com sucesso! Você não estará mais sujeito ao limite de 5 horas de jogo.","Parabéns! Seus dados pessoais foram verificados com sucesso!"],
6:["De acordo com as regras, {webName} adicionou a verificação do documento de identidade. Sua conta ainda não informou esse documento ou os dados não atendem aos requisitos. O acesso está sujeito a restrições. Visite o site oficial para atualizar suas informações."],
7:["Seu tempo de jogo está limitado e os benefícios no jogo foram reduzidos em 50%. Para cuidar da sua saúde, descanse e organize seu tempo de jogo."],
8:["Seu tempo acumulado online atingiu {onlineHour} horas."],
9:["Seu tempo de jogo está limitado. Para cuidar da sua saúde, saia do jogo e descanse. Caso permaneça online, sua saúde poderá ser afetada e você não receberá benefícios no jogo. O acesso normal será restaurado somente após permanecer offline por 5 horas."],
10:["Plataforma Lezi"],11:["4399"],12:["Desejamos que você se divirta"],13:["Divirta-se com Magic Campus"],
14:["1. Após verificar seus dados pessoais, sua conta ficará mais segura.\n2. Se esquecer sua senha ou sua conta for invadida, você poderá recuperá-la respondendo corretamente às perguntas de segurança.\n3. Ao preencher seus dados pessoais, informe corretamente as perguntas e respostas de segurança e o número do documento de identidade.\n<font color='#ff0000'>Atenção: as perguntas, respostas de segurança e o documento devem corresponder aos dados registrados no e-bank. As informações confirmadas não poderão ser alteradas!</font>"],
15:["Nome"],16:["Documento de identidade"],17:["Pergunta de segurança"],18:["Resposta de segurança"],19:["Proteção do número do documento"],20:["Por favor, verifique"],
21:["Qual é o nome da sua escola primária?"],22:["Qual é o nome do seu animal de estimação?"],23:["Qual é a sua data de nascimento?"],24:["Qual é o nome do seu pai?"],25:["Qual é o nome da sua mãe?"],26:["Qual foi o primeiro jogo que você jogou?"],27:["Personalizar"],28:["Selecione!"],
30:["Os campos de segurança e o documento de identidade não podem ficar vazios."],31:["Falha na confirmação"],32:["Pergunta de segurança incorreta"],33:["Resposta de segurança incorreta"],34:["As informações de segurança já foram configuradas. Não é necessário confirmá-las novamente!"],35:["Pergunta e resposta de segurança corretas. Dados pessoais configurados com sucesso."],36:["Informações de segurança configuradas com sucesso. Guarde esses dados para proteger sua conta."],37:["A pergunta e a resposta de segurança não correspondem."],38:["Número do documento de identidade incorreto. Verifique novamente!"],39:["Falha ao confirmar os dados"],40:["Falha na confirmação. Tente novamente!"],41:["VTC Online – Companhia de Mídia e Comunicação"]
}
PATTERN = re.compile(r"(?m)^([ \t]*)([A-Za-z_$][\w$]*)\[(0x[0-9a-fA-F]+|\d+)\]([ \t]*=[ \t]*)(.*?)(;[ \t]*(?:\r?\n|$))", re.S)
CONST_STRING = re.compile(r"(?m)^([ \t]*public\s+static\s+const\s+)([A-Za-z_$][\w$]*)(\s*:\s*String\s*=\s*)(.*?)(;[ \t]*(?:\r?\n|$))", re.S)

def parse(path):
    text = Path(path).read_text(encoding="utf-8-sig")
    return text, list(PATTERN.finditer(text))

def key(m):
    return m.group(2), int(m.group(3), 0)

def collapse_string_concat(expression):
    """Flatten FFDec's literal concatenations, including its extra unmatched wrapper close."""
    literal = re.compile(r'"(?:\\.|[^"\\])*"')
    values = []
    cursor = 0
    pluses = 0
    for match in literal.finditer(expression):
        between = expression[cursor:match.start()]
        for char in between:
            if char.isspace() or char in "()":
                continue
            if char == "+":
                pluses += 1
            else:
                # Dynamic or non-literal ActionScript expression: preserve as-is.
                return expression
        values.append(json.loads(match.group(0)))
        cursor = match.end()
    for char in expression[cursor:]:
        if char.isspace() or char in "()":
            continue
        if char == "+":
            pluses += 1
        else:
            return expression
    if len(values) < 2 or pluses != len(values) - 1:
        return expression
    return json.dumps("".join(values), ensure_ascii=False)

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("--source",required=True)
    ap.add_argument("--target",required=True)
    ap.add_argument("--output",required=True)
    a=ap.parse_args()
    _, src=parse(a.source)
    target, dst=parse(a.target)
    values=collections.defaultdict(list)
    for m in src: values[key(m)].append(m.group(5))
    counts=collections.Counter(key(m) for m in dst)
    source_counts=collections.Counter({k:len(v) for k,v in values.items()})
    extra=set(source_counts)-set(counts)
    if extra: raise SystemExit(f"Source assignments absent from current SWF: {sorted(extra)}")
    for k,n in source_counts.items():
        if counts[k]!=n: raise SystemExit(f"Duplicate count mismatch for {k}: source={n}, target={counts[k]}")
    seen=collections.Counter()
    def repl(m):
        k=key(m); i=seen[k]
        if k in values: rhs=values[k][i]
        elif k[0]=="ANTIADDICTCANVAS_U" and k[1] in ANTI:
            if i>=len(ANTI[k[1]]): raise SystemExit(f"Missing legacy translation for {k} occurrence {i}")
            rhs=json.dumps(ANTI[k[1]][i],ensure_ascii=False)
        else: rhs=m.group(5)
        seen[k]+=1
        return m.group(1)+m.group(2)+"["+m.group(3)+"]"+m.group(4)+rhs+m.group(6)
    merged=PATTERN.sub(repl,target)
    # Some Flash UI help copy is stored in named String constants rather than
    # indexed localization arrays. Overlay those constants by name as well.
    source_text=Path(a.source).read_text(encoding="utf-8-sig")
    source_matches=list(CONST_STRING.finditer(source_text))
    target_text=target
    source_constants={m.group(2):m.group(4) for m in source_matches}
    target_constants={m.group(2):m.group(4) for m in CONST_STRING.finditer(target_text)}
    if len(source_constants) != len(source_matches):
        raise SystemExit("Duplicate String constants in localization source")
    missing_constants=set(source_constants)-set(target_constants)
    if missing_constants:
        raise SystemExit(f"Source String constants absent from current SWF: {sorted(missing_constants)}")
    def replace_const(m):
        name=m.group(2)
        if name not in source_constants:
            return m.group(0)
        return m.group(1)+name+m.group(3)+source_constants[name]+m.group(5)
    merged=CONST_STRING.sub(replace_const,merged)
    # FFDec can export very long ActionScript strings as deeply nested
    # ("part" + "part") expressions. Its importer rejects some of these;
    # collapse compile-time literal concatenations without changing text.
    def normalize_assignment(m):
        rhs=collapse_string_concat(m.group(5))
        return m.group(1)+m.group(2)+"["+m.group(3)+"]"+m.group(4)+rhs+m.group(6)
    merged=PATTERN.sub(normalize_assignment,merged)
    if collections.Counter(key(m) for m in PATTERN.finditer(merged))!=counts:
        raise SystemExit("Output assignment inventory differs from compiled class")
    for k,v in values.items():
        if seen[k]!=len(v): raise SystemExit(f"Not all supplied values applied for {k}")
    expected=sum(counts.get(("ANTIADDICTCANVAS_U",i),0) for i in ANTI)
    applied=sum(seen.get(("ANTIADDICTCANVAS_U",i),0) for i in ANTI)
    if applied!=expected: raise SystemExit(f"Legacy anti-addiction coverage mismatch: {applied}/{expected}")
    out=Path(a.output); out.parent.mkdir(parents=True,exist_ok=True); out.write_text(merged,encoding="utf-8")
    print(f"Preserved {len(dst)} compiled assignments; applied {len(src)} supplied assignments; translated {applied} legacy anti-addiction assignments.")

if __name__=="__main__": main()
