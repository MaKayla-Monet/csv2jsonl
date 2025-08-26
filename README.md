# csv2jsonl

##Objective
Go app that converts a csv into a json lines file by reading the csv headers, converting each row into go struct, and writing one json object per line.

## Build
   bash
go build -o csv2json.

##Code to Run
./csv2jsonl <input.csv> <output.jl>

##Verify Output
head -n 3 housesOutput.jl
wc -l housesOutput.jl

##Test the Code
go test -v

###AI Assistance
Used to sketch project outline, checkpoints, and resolve errors.

