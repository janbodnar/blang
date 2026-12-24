main() {

    printf("%d",char("abcde",0)*100+char("abcde",4));
}
char(s,n) return((s[n/4]>>(27-9*(n%4)))&0777);
