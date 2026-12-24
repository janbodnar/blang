"""Parse the inventoried examples using local copies of the three HTML sources."""

import argparse
from html.parser import HTMLParser
import json
from pathlib import Path
import re
import subprocess
from tempfile import TemporaryDirectory


class PreBlocks(HTMLParser):
    def __init__(self):
        super().__init__()
        self.blocks = []
        self.inside_pre = False

    def handle_starttag(self, tag, attrs):
        if tag == "pre":
            self.inside_pre = True
            self.blocks.append("")

    def handle_endtag(self, tag):
        if tag == "pre":
            self.inside_pre = False

    def handle_data(self, data):
        if self.inside_pre:
            self.blocks[-1] += data


def main_body(body):
    return "main() {\n" + body + "\n}\n"


def adapt(group, block):
    """Use small syntax harnesses. The execution adaptations remain in the inventory."""
    def source(number):
        return block(number).strip()

    if group == "T":
        return {
            "004": [main_body("auto b,f,g,i,x;\n" + source(4) + ";")],
            "005": [main_body("auto X;\n" + source(5) + ";")],
            "006": [main_body("auto x;\n" + source(6) + ";")],
            "010": [main_body("auto x; " + source(10).replace("rvalue", "1")
                              .replace("statement1", "x=2;").replace("statement2", "x=3;"))],
            "012": [main_body(source(12).replace("rvalue", "0").replace("statement", ";")
                              .replace("]", "}"))],
            "021": ["start() { " + source(21) + " }\nmain();\n"],
            "025": [source(25) + "\n" + main_body("extrn printn; printn(15,8);")],
            "027": [source(27).replace("`", "'").replace("x < O", "x < 0")
                    .replace(":1O", ":10").replace("while(c=char(x, j++))", "j=0;\n\t\twhile((c=char(x, j++))")
                    + "\n" + source(25) + "\n" + main_body('extrn printf; printf("%d",1);')],
            "034": [main_body("auto aut,external; " +
                              source(34).splitlines()[0].replace("automatic", "aut").replace("100.", "100"))],
        }

    if group == "J":
        convert = (source(44).replace("i = O", "i = 0").replace("'/", "*/")
                   .replace("j =-1", "j = -1").replace("C = char", "c = char").replace("s = 1", "sign = 1"))
        snide = source(46)
        snide = re.sub(r"^.*(?:extrn wr\.unit|auto u;|wr\.unit =).*$\n", "", snide, flags=re.M)
        snide = snide.replace('printf("error number %d, %s*n\'*,errno,mess[errno]");',
                              'printf("error number %d, %s*n",errno,mess[errno]);')
        snide = snide.replace("snide(errno) {", "snide(errno) {\n   extrn mess;")
        return {
            "003": [main_body("auto b,c,d[3]; " + source(3) + ";") + "a(x) return(x);"],
            "004": [main_body("auto x,y; " + source(4) + ";")],
            "005": [main_body("auto a,b,x; " + line + ";") for line in source(5).splitlines()],
            "006": [main_body("auto x; " + source(6) + ";")],
            "007": [main_body(source(7) + ";") + "f(x) return(x); g(x) return(x);"],
            "010": [main_body("auto a,b,x; " + source(10))],
            "012": [main_body("auto i; " + source(12)) + "f();"],
            "013": [main_body("auto v[1],i; i = -1; " + source(13))],
            "016": [main_body("auto x,y,z; " + source(16))],
            "020": [main_body("auto i,j,x,xy; i=2; " + source(20).replace("...", ";\n}") +
                              "\nreturn;") + "f(i) return(i); g(j) return(j);"],
            "021": [main_body(source(21))],
            "022": [main_body(source(22).replace("rvalue", "1"))],
            "027": [main_body(source(27)), main_body(source(27).replace(";", ": ;"))],
            "028": ["start() { " + source(28) + " }\nmain();\n"],
            "033": [source(33) + "\n" + main_body("min(1,2);")],
            "034": [main_body(source(34))],
            "037": [main_body(source(37))],
            "043A": [main_body(next(line.strip() for line in source(43).splitlines() if line.strip().startswith("while")))],
            "044": [convert + "\n" + main_body('auto v[2]; convert("1,-2",v);')],
            "045": [source(45).replace("s~i~c", "s,i,c") + "\n" + main_body('lower("A1b");')],
            "046A": [snide + "\n" + main_body("snide(0);")],
            "061": [main_body("auto a; a=64; " + source(61) + " label: ;")],
            "062": [main_body("auto a; a=64; " + source(62).replace("!= O", "!= 0") + " label: ;")],
        }

    getstr = source(58).replace("auto c,i;", "auto c,i; i=0;")
    return {
        "001": [re.sub(r"-- (?:more )?statements --", ";", source(1))],
        "004": [source(4) + "\n" + source(71)],
        "005": [main_body("auto x,a,b; " + source(5) + ";")],
        "007": [main_body("auto c; " + source(7))],
        "010": [main_body(source(10).splitlines()[0]) + "put2char(x,y) { putchar(x); putchar(y); }"],
        "015": [main_body("auto a,b,t; " + source(15))],
        "016": [main_body("auto c; " + source(16))],
        "017": [main_body(source(17))],
        "018": [main_body("auto c; " + source(18))],
        "021": [main_body("auto a,b,x,y; " + source(21) + ";") + "f(x) return(x); g(x) return(x);"],
        "022": [main_body("auto c; " + source(22) + ";")],
        "024": [main_body(source(24).replace("---", ";"))],
        "026": [main_body("auto a,b,x; " + source(26))],
        "027": [main_body("auto x; " + re.sub(r"-{3,4}(?=\))", "1", source(27)).replace("-----", "x=1;"))],
        "028": [main_body("auto a,b,x; " + source(28))],
        "029": [main_body(source(29))],
        "030": [main_body("auto k; k=0; " + source(30) + ";")],
        "031": [main_body("auto x,k; k=0; " + source(31) + ";")],
        "032": [main_body("auto x,k; k=0; " + source(32) + ";")],
        "033": [main_body("auto c,i; " + source(33).replace("= o", "= 0"))],
        "034": [main_body("auto x,y; " + source(34) + ";")],
        "035": [main_body("auto x; x=1; " + source(35) + ";")],
        "036": [main_body("auto x; x=20; " + source(36) + ";")],
        "037": [main_body("auto x; x=20; " + source(37) + ";")],
        "038": [main_body("auto x; x=20; " + source(38) + ";")],
        "039": [main_body("auto x; x=20; " + source(39) + ";")],
        "040": [main_body("auto x,y,z; x=1; y=2; z=1; " + source(40) + ";")],
        "041": [main_body("auto x,y,z; x=1; y=2; z=1; " + source(41) + ";")],
        "042": [main_body("auto c,i; " + source(42))],
        "043": [main_body(source(43) + " ;")],
        "044": [main_body("auto sum,i,v[2],n; " + source(44).replace("= o", "= 0").replace("V[", "v["))],
        "045": [main_body("auto i; extrn v; " + source(45)) + "v[] 1,0;"],
        "046": [main_body(source(46) + " ;") + "v[1];"],
        "047": [source(47) + "\n" + main_body("extrn v; v[0];")],
        "048": [source(48) + "\n" + main_body("extrn v; v[0];")],
        "049": [main_body(source(49).replace("---", ";").replace("...", "1;"))],
        "050": [main_body("auto x[1];\n" + "\n".join(
            line.replace(" is equivalent to ", " == ") + ";" for line in source(50).splitlines()
        ))],
        "051": [main_body(source(51) + ";")],
        "052": [main_body(source(52) + ";")],
        "053": [main_body('printf("%s", ' + source(53) + ");")],
        "054": [source(54).replace("world'*", 'world"') + "\n" + main_body("extrn a,b,v; a; b; v[0];")],
        "055": [source(55) + "\n" + main_body('auto s[2]; strcopy(s,"abc");')],
        "056": [source(56) + "\n" + main_body('char("abcd",0);')],
        "057": [source(57) + "\n" + main_body('char("abcd",0);')],
        "058": [getstr + "\n" + main_body("auto s[20]; getstr(s);")],
        "059": [getstr + "\n" + main_body(source(59)) +
                "putstr(s) { auto i,c; i=0; while ((c=char(s,i++))!='*e') putchar(c); }"],
        "060": [main_body("auto c; " + source(60)) + "print(); subs(); delete(); error();"],
        "071": [source(71) + "\n" + main_body("putnumb(15);")],
        "072": [source(72) + "\n" + main_body("auto a,b; flip(a,b);")],
        "073": [source(74).replace("t = *y", "t = *x") + "\n" + main_body("auto a,b; " + source(73))],
        "074": [flip + "\n" + main_body("auto a,b; flip(&a,&b);")
                for flip in (source(74), source(74).replace("t = *y", "t = *x"))],
        "076": [main_body("auto tod; " + source(76) + ";")],
        "084": [main_body(source(84))],
    }


def check_example(binary, filename, profile, example, variant):
    result = subprocess.run(
        [str(binary), "ast", "--profile=" + profile, str(filename)],
        capture_output=True, text=True, timeout=30, check=False,
    )
    if example in ("EX-J-005", "EX-K-076"):
        if result.returncode != 1 or result.stdout or not re.search(
            r":\d+:\d+: parse E_LVALUE:", result.stderr,
        ):
            raise ValueError(f"{example}/{variant}: expected E_LVALUE, got {result.stderr!r}")
        return
    if result.returncode or result.stderr:
        raise ValueError(f"{example}/{variant}: {result.stderr.strip()}")
    tree = json.loads(result.stdout)
    if tree["profile"] != profile or not tree["definitions"]:
        raise ValueError(f"{example}/{variant}: empty AST or incorrect profile")
    if example == "EX-J-027":
        actual = tree["definitions"][0]["body"]["statements"][0]["kind"]
        expected = ("expression", "label")[variant]
        if actual != expected:
            raise ValueError(f"{example}/{variant}: expected {expected}, got {actual}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    for name in ("kbman", "bref", "btut"):
        parser.add_argument(name, type=Path, help=f"local {name}.html source")
    args = parser.parse_args()
    binary = args.binary.resolve()
    manifest = json.loads((Path(__file__).parent / "sources/example-manifest.json").read_text())
    rows = [row for row in manifest["rows"] if row["status"].startswith("planned")]
    rows.extend({"id": example, "status": "planned adapted"} for example in ("EX-J-043A", "EX-J-046A"))
    failures = []
    cases = 0
    with TemporaryDirectory(prefix="blang-examples-") as directory:
        for group, path in zip("TJK", (args.kbman, args.bref, args.btut)):
            html = PreBlocks()
            html.feed(path.read_text(encoding="utf-8"))
            if len(html.blocks) != manifest["counts"][group]:
                parser.error(f"{path} contains {len(html.blocks)} PRE blocks; expected {manifest['counts'][group]}")

            def block(number):
                return html.blocks[number - 1]

            adaptations = adapt(group, block)
            profile = "thompson" if group == "T" else "johnson"
            for row in rows:
                _, source_group, number = row["id"].split("-")
                if source_group != group:
                    continue
                sources = [block(int(number))] if row["status"] == "planned runnable" else adaptations.pop(number)
                for variant, source in enumerate(sources):
                    cases += 1
                    file = Path(directory) / f"{row['id']}-{variant}.b"
                    file.write_text(source, encoding="utf-8")
                    try:
                        check_example(binary, file, profile, row["id"], variant)
                    except ValueError as error:
                        failures.append(str(error))
            if adaptations:
                parser.error(f"unused adaptations for {group}: {', '.join(adaptations)}")
    if failures:
        parser.exit(1, "\n".join(failures) + "\n")
    print(f"PASS: {len(rows)} inventoried examples checked in {cases} parser cases.")


if __name__ == "__main__":
    main()
