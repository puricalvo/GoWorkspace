var socket=new WebSocket("ws://localhost:8000/socket")
window.onload=function(){
    llenarMenu()
    listar()
}

function listar(){
    var idtiporol=get("txtidtiporol")
    fetchGet("/obtenertiporol/"+idtiporol,function(data){
        set("txtidtiporolformulario",data.Idtiporol)
        set("txtnombretiporol",data.Nombre)
        set("txtdescripcion",data.Descripciontiporol)
    })
    
    pintar("/listarpagina",["Id Pagina","Mensaje","Ruta"],
        ["Idpagina","Mensaje","Ruta"],"divTabla",false,false,"Idpagina",
        undefined,false,true,true,function(){
            fetchGet("/obtenerpaginatiporol/"+idtiporol,function(data){
                for(var i=0;i<data.length;i++){
                    document.getElementById("chk"+data[i].Idpagina).checked=true
                }
            
            })
        });
}

function mostrarAlerta(){
    // Validaciones
    var id = get("txtidtiporol")=="" ? 0 : get("txtidtiporol") * 1;
    var nombre = get("txtnombretiporol");
    var descripcion = get("txtdescripcion");
    var exito=true;
    var checksSeleccionados = obtenerCheckSeleccionados();
    alerta(checksSeleccionados)
    var contenido="<ul>";
        if(nombre == "" ){
        contenido+="<ol class='alert alert-danger mt-2'>Debe ingresar el nombre</ol>"
        exito=false
    }
        if(descripcion == "" ){
         contenido+="<ol class='alert alert-danger mt-2'>Debe ingresar la descripcion</ol>"
         exito=false
    } 
    contenido+="</ul>";
    document.getElementById("divErrores").innerHTML=contenido;
    
    if(exito){
    confirmacion().then((result) => {
        if (result.value) {
            alerta()
            var objetotiporol={
                Idtiporol:id,
                Nombre:nombre,
                Descripciontiporol:descripcion,
                Idpaginascadena:checksSeleccionados
            }
            fetchPost("/guardartiporol",objetotiporol,true,function(){
                socket.send("editartiporol")
                document.location.href="/paginatiporol"
            })
        }
      })
    }
}
