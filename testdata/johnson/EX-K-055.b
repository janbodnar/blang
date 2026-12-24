strcopy(sl ,s2){
   auto i;
   i = 0;
   while (lchar(sl,i,char(s2,i)) != '*e') i++;
  }
main() {
    auto s[2]; strcopy(s,"abcde"); printf("%s %d",s,char(s,5));
}
