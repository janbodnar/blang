main() {

    printf("%d",char("abcde",0)*100+char("abcde",4));
}
char(s, n){
     auto y,sh,cpos;
     y = s[n/4];        /* word containing n-th char */
     cpos = n%4;        /* position of char in word */
     sh = 27-9*cpos;    /* bit positions to shift */
     y =  (y>>sh)&0777; /* shift and mask all but 9 bits */
     return(y);         /* return character to caller */
   }
