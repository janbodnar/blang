main() {

            extrn printf,char,lchar;
            auto s; s="ABCDEFGH";
            printf("%d %d %d %d",char(s,8),lchar(s,8,1023),char(s,8),char(s,9));

}
