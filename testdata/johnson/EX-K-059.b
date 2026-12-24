getstr(s){
   auto c,i; i=0;
   while ((c=getchar()) != '*n') lchar(s,i++,c);
   lchar(s,i,'*e');
   return(s) ;
   }
main() {
auto s[20] ;
   putstr(getstr(s)); putchar('*n');
}
putstr(s) { auto i,c; i=0; while ((c=char(s,i++))!='*e') putchar(c); }
