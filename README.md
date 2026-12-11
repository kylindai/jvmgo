# pwd
> jvmgo git:(main)

# init
go mod init

# build for each chapter
go build -o bin/ch01 ./ch01
go build -o bin/ch02 ./ch02
go build -o bin/ch03 ./ch03

# compile java 
javac java/HelloWorld.java
# run java class
java -cp java HelloWorld
# run classpy (download from https://github.com/zxh0/classpy)
java -jar bin/classpy.jar

# run ch02 read class
./bin/ch02 -cp java HelloWorld
# run ch03 load class
./bin/ch03 -cp java ClassFileTest

# new chapter
mkdir ch05 ch05/classpath ch05/classfile ch05/rtda
cp ch04/*.go ch05
cp ch04/classpath/*.go ch05/classpath
cp ch04/classfile/*.go ch05/classfile
cp ch04/rtda/*.go ch05/rtda