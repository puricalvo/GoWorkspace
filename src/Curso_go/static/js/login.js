function Ingresar(){

    var usuario=get("txtusuario")
    var contra=get("txtcontra")
    if (usuario == "") {
        errorModal("Debe ingresar el usuario")
        return;
    }
    if (contra == "") {
        errorModal("Debe ingresar la contraseña")
        return;
    }
    fetchGet("/login/"+usuario+"/"+contra,function(data){
        if(data == "1"){
            window.location.href="/categoria"
        }else{
            errorModal("Usuario o Contraseña incorrecta") 
        }
    })

}