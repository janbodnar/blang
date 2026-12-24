getstr(s){
   auto c,i; i=0;
   while ((c=getchar()) != '*n') lchar(s,i++,c);
   lchar(s,i,'*e');
   return(s) ;
   }
main() {
    auto s[20]; printf("%s %d",getstr(s),char(s,3));
}
