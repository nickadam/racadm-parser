# From stdin
cat racadm_output.txt | ./racadm-parser
racadm getracinfo | ./racadm-parser

# From file
./racadm-parser racadm_output.txt

# Pipe directly from racadm command
ssh root@idrac racadm getracinfo | ./racadm-parser
